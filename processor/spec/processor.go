package spec

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/c360/semstreams/component"
	"github.com/c360/semstreams/graph"
	"github.com/c360/semstreams/message"
	"github.com/c360/semstreams/natsclient"

	"github.com/c360/semmem/entity"
	"github.com/c360/semmem/input/filewatcher"

	"github.com/c360/semstreams/errors"
)

// Processor processes specification markdown files
type Processor struct {
	config     Config
	natsClient *natsclient.Client
	logger     *slog.Logger
	ctx        context.Context // Context from Start(), used by message handlers
	state      component.State
	healthy    bool
	errorCount int
	lastError  string
	startTime  time.Time
	msgCount   uint64
	mu         sync.RWMutex

}

// ComponentDependencies are the dependencies required by Processor
type ComponentDependencies struct {
	NATSClient *natsclient.Client
	Logger     *slog.Logger
}

// NewProcessor creates a new Processor component
func NewProcessor(cfg Config, deps ComponentDependencies) (*Processor, error) {
	if err := cfg.Validate(); err != nil {
		return nil, errors.WrapInvalid(err, "Processor", "NewProcessor", "validate config")
	}

	if deps.NATSClient == nil {
		return nil, errors.WrapFatal(fmt.Errorf("nil NATS client"), "Processor", "NewProcessor", "NATS client required")
	}

	logger := deps.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return &Processor{
		config:     cfg,
		natsClient: deps.NATSClient,
		logger:     logger,
		state:      component.StateCreated,
		healthy:    true,
	}, nil
}

// Initialize sets up the spec processor
func (sp *Processor) Initialize() error {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	if sp.state != component.StateCreated {
		return errors.WrapInvalid(fmt.Errorf("invalid state: %s", sp.state), "Processor", "Initialize", "component already initialized")
	}

	sp.state = component.StateInitialized
	sp.logger.Info("Processor initialized")

	return nil
}

// Start begins processing spec files
func (sp *Processor) Start(ctx context.Context) error {
	sp.mu.Lock()
	if sp.state != component.StateInitialized {
		sp.mu.Unlock()
		return errors.WrapInvalid(fmt.Errorf("invalid state: %s", sp.state), "Processor", "Start", "component not initialized")
	}
	sp.ctx = ctx // Store context for message handlers
	sp.state = component.StateStarted
	sp.startTime = time.Now()
	sp.mu.Unlock()

	sp.logger.Info("Processor starting")

	// Subscribe to input subject
	inputSubject := sp.config.Ports.Inputs[0].Subject

	if err := sp.natsClient.Subscribe(ctx, inputSubject, sp.handleFileEvent); err != nil {
		return errors.WrapTransient(err, "Processor", "Start", fmt.Sprintf("subscribe to %s", inputSubject))
	}

	sp.logger.Info("Processor started", "subject", inputSubject)
	return nil
}

// Stop stops the spec processor
func (sp *Processor) Stop(timeout time.Duration) error {
	_ = timeout // No cleanup operations currently - just state transition

	sp.mu.Lock()
	defer sp.mu.Unlock()

	if sp.state != component.StateStarted {
		return nil // Already stopped
	}

	sp.logger.Info("Processor stopping")

	// Note: NATS subscriptions are managed by the client and will be cleaned up on disconnect

	sp.state = component.StateStopped
	sp.logger.Info("Processor stopped")

	return nil
}

// handleFileEvent processes file change events
func (sp *Processor) handleFileEvent(ctx context.Context, data []byte) {
	// Parse file event
	var fileEvent filewatcher.FileEvent
	if err := json.Unmarshal(data, &fileEvent); err != nil {
		sp.logger.Error("Failed to unmarshal file event", "error", err)
		sp.recordError(err)
		return
	}

	sp.logger.Debug("Processing file event",
		"path", fileEvent.Path,
		"operation", fileEvent.Operation)

	// Handle deletion
	if fileEvent.Operation == filewatcher.OperationDeleted {
		sp.handleDelete(ctx, &fileEvent)
		return
	}

	// Handle creation/modification
	if err := sp.processSpecFile(ctx, &fileEvent); err != nil {
		sp.logger.Error("Failed to process spec file",
			"path", fileEvent.Path,
			"error", err)
		sp.recordError(err)
		return
	}

	sp.mu.Lock()
	sp.msgCount++
	sp.mu.Unlock()
}

// processSpecFile processes a spec file and emits entities
func (sp *Processor) processSpecFile(ctx context.Context, fileEvent *filewatcher.FileEvent) error {
	// Read file content
	content, err := os.ReadFile(fileEvent.AbsolutePath)
	if err != nil {
		return errors.WrapTransient(err, "Processor", "handleFileEvent", "read file")
	}

	// Convert ModTime to time.Time
	modTime := time.UnixMilli(fileEvent.ModTime)

	// Parse spec
	parsed, err := ParseSpec(content, fileEvent.Path, modTime)
	if err != nil {
		return errors.WrapInvalid(err, "Processor", "handleFileEvent", "parse specification")
	}

	// Set content reference (hash of content)
	hash := sha256.Sum256(content)
	parsed.Entity.ContentRef = hex.EncodeToString(hash[:])
	parsed.Entity.Hash = parsed.Entity.ContentRef

	// Convert to EntityState
	entityState := parsed.Entity.ToEntityState()

	// Add cross-reference edges
	for _, ref := range parsed.CrossRefs {
		edge := graph.Edge{
			ToEntityID: extractSpecIDFromPath(ref),
			EdgeType:   "spec.references",
			CreatedAt:  time.Now(),
		}
		entityState.Edges = append(entityState.Edges, edge)
	}

	// Add issue reference edges
	for _, issueRef := range parsed.IssueRefs {
		edge := graph.Edge{
			ToEntityID: entity.NewEntityID("issues", "", issueRef),
			EdgeType:   "spec.implements",
			CreatedAt:  time.Now(),
		}
		entityState.Edges = append(entityState.Edges, edge)
	}

	// Emit entity state
	if err := sp.emitEntityState(ctx, entityState); err != nil {
		return errors.WrapTransient(err, "Processor", "handleFileEvent", "emit entity state")
	}

	sp.logger.Info("Spec processed",
		"entity_id", parsed.Entity.EntityID,
		"title", parsed.Entity.Title,
		"cross_refs", len(parsed.CrossRefs),
		"issue_refs", len(parsed.IssueRefs))

	return nil
}

// handleDelete handles spec file deletion
func (sp *Processor) handleDelete(ctx context.Context, fileEvent *filewatcher.FileEvent) {
	// Extract spec name from file path
	specName := extractSpecNameFromPath(fileEvent.Path)
	entityID := entity.NewEntityID("specs", "", specName)

	// Create deletion entity state
	entityState := &graph.EntityState{
		Node: graph.NodeProperties{
			ID:     entityID,
			Type:   string(entity.TypeSpec),
			Status: graph.StatusInactive,
		},
		Edges:       []graph.Edge{},
		Triples:     []message.Triple{},
		MessageType: "semmem.entity.spec.v1",
		Version:     1,
		UpdatedAt:   time.UnixMilli(fileEvent.ModTime),
	}

	if err := sp.emitEntityState(ctx, entityState); err != nil {
		sp.logger.Error("Failed to emit deletion", "entity_id", entityID, "error", err)
		sp.recordError(err)
		return
	}

	sp.logger.Info("Spec deleted", "entity_id", entityID)
}

// emitEntityState emits an entity state to NATS
func (sp *Processor) emitEntityState(ctx context.Context, entityState *graph.EntityState) error {
	// Marshal entity state
	data, err := json.Marshal(entityState)
	if err != nil {
		return errors.WrapInvalid(err, "Processor", "emitEntityState", "marshal entity state")
	}

	// Publish to output subject
	outputSubject := sp.config.Ports.Outputs[0].Subject

	if err := sp.natsClient.Publish(ctx, outputSubject, data); err != nil {
		return errors.WrapTransient(err, "Processor", "emitEntityState", fmt.Sprintf("publish to %s", outputSubject))
	}

	return nil
}

// recordError records an error for health reporting
func (sp *Processor) recordError(err error) {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	sp.errorCount++
	sp.lastError = err.Error()
	sp.healthy = false
}

// extractSpecIDFromPath extracts a spec ID from a file path
func extractSpecIDFromPath(path string) string {
	// Remove leading paths and extension
	specName := path
	if idx := lastIndexAny(specName, "/\\"); idx >= 0 {
		specName = specName[idx+1:]
	}
	if idx := lastIndexAny(specName, "."); idx >= 0 {
		specName = specName[:idx]
	}
	return entity.NewEntityID("specs", "", specName)
}

// extractSpecNameFromPath extracts a spec name from a file path
func extractSpecNameFromPath(path string) string {
	specName := path
	if idx := lastIndexAny(specName, "/\\"); idx >= 0 {
		specName = specName[idx+1:]
	}
	if idx := lastIndexAny(specName, "."); idx >= 0 {
		specName = specName[:idx]
	}
	return specName
}

// lastIndexAny returns the index of the last occurrence of any character in chars
func lastIndexAny(s string, chars string) int {
	for i := len(s) - 1; i >= 0; i-- {
		for _, c := range chars {
			if rune(s[i]) == c {
				return i
			}
		}
	}
	return -1
}

// Discoverable interface implementation

// Meta returns component metadata including name, type, description, and version.
func (sp *Processor) Meta() component.Metadata {
	return component.Metadata{
		Name:        "spec",
		Type:        "processor",
		Description: "Parses specification markdown files and extracts semantic entities",
		Version:     "1.0.0",
	}
}

// InputPorts returns the input ports that this component consumes from.
func (sp *Processor) InputPorts() []component.Port {
	ports := make([]component.Port, len(sp.config.Ports.Inputs))
	for i, input := range sp.config.Ports.Inputs {
		ports[i] = component.Port{
			Name:        input.Name,
			Direction:   component.DirectionInput,
			Required:    true,
			Description: "File change events from FileWatcher",
			Config: component.NATSPort{
				Subject: input.Subject,
			},
		}
	}
	return ports
}

// OutputPorts returns the output ports that this component produces to.
func (sp *Processor) OutputPorts() []component.Port {
	ports := make([]component.Port, len(sp.config.Ports.Outputs))
	for i, output := range sp.config.Ports.Outputs {
		ports[i] = component.Port{
			Name:        output.Name,
			Direction:   component.DirectionOutput,
			Required:    true,
			Description: "Parsed spec entities",
			Config: component.NATSPort{
				Subject: output.Subject,
			},
		}
	}
	return ports
}

// ConfigSchema returns the JSON schema for component configuration.
func (sp *Processor) ConfigSchema() component.ConfigSchema {
	return component.ConfigSchema{
		Properties: map[string]component.PropertySchema{
			"extract_sections": {
				Type:        "bool",
				Description: "Extract sections from markdown",
				Default:     true,
			},
			"parse_frontmatter": {
				Type:        "bool",
				Description: "Parse YAML frontmatter",
				Default:     true,
			},
			"detect_references": {
				Type:        "bool",
				Description: "Detect cross-references in content",
				Default:     true,
			},
			"store_content": {
				Type:        "bool",
				Description: "Store full content in ObjectStore",
				Default:     true,
			},
		},
		Required: []string{},
	}
}

// Health returns the current health status of the component.
func (sp *Processor) Health() component.HealthStatus {
	sp.mu.RLock()
	defer sp.mu.RUnlock()

	var uptime time.Duration
	if !sp.startTime.IsZero() {
		uptime = time.Since(sp.startTime)
	}

	return component.HealthStatus{
		Healthy:    sp.healthy,
		LastCheck:  time.Now(),
		ErrorCount: sp.errorCount,
		LastError:  sp.lastError,
		Uptime:     uptime,
	}
}

// DataFlow returns metrics about message throughput and processing rates.
func (sp *Processor) DataFlow() component.FlowMetrics {
	sp.mu.RLock()
	defer sp.mu.RUnlock()

	var mps float64
	if !sp.startTime.IsZero() {
		elapsed := time.Since(sp.startTime).Seconds()
		if elapsed > 0 {
			mps = float64(sp.msgCount) / elapsed
		}
	}

	return component.FlowMetrics{
		MessagesPerSecond: mps,
		BytesPerSecond:    0, // Not tracked
		ErrorRate:         0,
		LastActivity:      time.Now(),
	}
}

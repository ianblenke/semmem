package docs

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
	"github.com/c360/semstreams/errors"
	"github.com/c360/semstreams/graph"
	"github.com/c360/semstreams/message"
	"github.com/c360/semstreams/natsclient"

	"github.com/c360/semmem/entity"
	"github.com/c360/semmem/input/filewatcher"
)

// Processor processes documentation markdown files
type Processor struct {
	config     Config
	natsClient *natsclient.Client
	logger     *slog.Logger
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

// Initialize sets up the docs processor
func (dp *Processor) Initialize() error {
	dp.mu.Lock()
	defer dp.mu.Unlock()

	if dp.state != component.StateCreated {
		return errors.WrapInvalid(fmt.Errorf("invalid state: %s", dp.state), "Processor", "Initialize", "component already initialized")
	}

	dp.state = component.StateInitialized
	dp.logger.Info("Processor initialized")

	return nil
}

// Start begins processing doc files
func (dp *Processor) Start(ctx context.Context) error {
	dp.mu.Lock()
	if dp.state != component.StateInitialized {
		dp.mu.Unlock()
		return errors.WrapInvalid(fmt.Errorf("invalid state: %s", dp.state), "Processor", "Start", "component not initialized")
	}
	dp.state = component.StateStarted
	dp.startTime = time.Now()
	dp.mu.Unlock()

	dp.logger.Info("Processor starting")

	// Subscribe to input subject
	inputSubject := dp.config.Ports.Inputs[0].Subject

	if err := dp.natsClient.Subscribe(ctx, inputSubject, dp.handleFileEvent); err != nil {
		return errors.WrapTransient(err, "Processor", "Start", fmt.Sprintf("subscribe to %s", inputSubject))
	}

	dp.logger.Info("Processor started", "subject", inputSubject)
	return nil
}

// Stop stops the docs processor
func (dp *Processor) Stop(timeout time.Duration) error {
	_ = timeout // No cleanup operations currently - just state transition

	dp.mu.Lock()
	defer dp.mu.Unlock()

	if dp.state != component.StateStarted {
		return nil // Already stopped
	}

	dp.logger.Info("Processor stopping")

	// Note: NATS subscriptions are managed by the client and will be cleaned up on disconnect

	dp.state = component.StateStopped
	dp.logger.Info("Processor stopped")

	return nil
}

// handleFileEvent processes file change events
func (dp *Processor) handleFileEvent(ctx context.Context, data []byte) {
	// Parse file event
	var fileEvent filewatcher.FileEvent
	if err := json.Unmarshal(data, &fileEvent); err != nil {
		dp.logger.Error("Failed to unmarshal file event", "error", err)
		dp.recordError(err)
		return
	}

	dp.logger.Debug("Processing file event",
		"path", fileEvent.Path,
		"operation", fileEvent.Operation)

	// Handle deletion
	if fileEvent.Operation == filewatcher.OperationDeleted {
		dp.handleDelete(ctx, &fileEvent)
		return
	}

	// Handle creation/modification
	if err := dp.processDocFile(ctx, &fileEvent); err != nil {
		dp.logger.Error("Failed to process doc file",
			"path", fileEvent.Path,
			"error", err)
		dp.recordError(err)
		return
	}

	dp.mu.Lock()
	dp.msgCount++
	dp.mu.Unlock()
}

// processDocFile processes a doc file and emits entities
func (dp *Processor) processDocFile(ctx context.Context, fileEvent *filewatcher.FileEvent) error {
	// Read file content
	content, err := os.ReadFile(fileEvent.AbsolutePath)
	if err != nil {
		return errors.WrapTransient(err, "Processor", "handleFileEvent", "read file")
	}

	// Convert ModTime to time.Time
	modTime := time.UnixMilli(fileEvent.ModTime)

	// Parse doc
	parsed, err := ParseDoc(content, fileEvent.Path, modTime)
	if err != nil {
		return errors.WrapInvalid(err, "Processor", "handleFileEvent", "parse document")
	}

	// Set content reference (hash of content)
	hash := sha256.Sum256(content)
	parsed.Entity.ContentRef = hex.EncodeToString(hash[:])
	parsed.Entity.Hash = parsed.Entity.ContentRef

	// Convert to EntityState
	entityState := parsed.Entity.ToEntityState()

	// Add spec reference edges
	for _, ref := range parsed.SpecRefs {
		edge := graph.Edge{
			ToEntityID: extractSpecIDFromPath(ref),
			EdgeType:   "doc.references",
			CreatedAt:  time.Now(),
		}
		entityState.Edges = append(entityState.Edges, edge)
	}

	// Add issue reference edges
	for _, issueRef := range parsed.IssueRefs {
		edge := graph.Edge{
			ToEntityID: entity.NewEntityID("issues", "", issueRef),
			EdgeType:   "doc.describes",
			CreatedAt:  time.Now(),
		}
		entityState.Edges = append(entityState.Edges, edge)
	}

	// Add code reference edges
	for _, codeRef := range parsed.CodeRefs {
		edge := graph.Edge{
			ToEntityID: extractCodeIDFromPath(codeRef),
			EdgeType:   "doc.describes",
			CreatedAt:  time.Now(),
		}
		entityState.Edges = append(entityState.Edges, edge)
	}

	// Emit entity state
	if err := dp.emitEntityState(ctx, entityState); err != nil {
		return errors.WrapTransient(err, "Processor", "handleFileEvent", "emit entity state")
	}

	dp.logger.Info("Doc processed",
		"entity_id", parsed.Entity.EntityID,
		"title", parsed.Entity.Title,
		"spec_refs", len(parsed.SpecRefs),
		"issue_refs", len(parsed.IssueRefs),
		"code_refs", len(parsed.CodeRefs))

	return nil
}

// handleDelete handles doc file deletion
func (dp *Processor) handleDelete(ctx context.Context, fileEvent *filewatcher.FileEvent) {
	// Extract doc name from file path
	docName := extractDocNameFromPath(fileEvent.Path)
	entityID := entity.NewEntityID("docs", "", docName)

	// Create deletion entity state
	entityState := &graph.EntityState{
		Node: graph.NodeProperties{
			ID:     entityID,
			Type:   string(entity.TypeDoc),
			Status: graph.StatusInactive,
		},
		Edges:       []graph.Edge{},
		Triples:     []message.Triple{},
		MessageType: "semmem.entity.doc.v1",
		Version:     1,
		UpdatedAt:   time.UnixMilli(fileEvent.ModTime),
	}

	if err := dp.emitEntityState(ctx, entityState); err != nil {
		dp.logger.Error("Failed to emit deletion", "entity_id", entityID, "error", err)
		dp.recordError(err)
		return
	}

	dp.logger.Info("Doc deleted", "entity_id", entityID)
}

// emitEntityState emits an entity state to NATS
func (dp *Processor) emitEntityState(ctx context.Context, entityState *graph.EntityState) error {
	// Marshal entity state
	data, err := json.Marshal(entityState)
	if err != nil {
		return errors.WrapInvalid(err, "Processor", "emitEntityState", "marshal entity state")
	}

	// Publish to output subject
	outputSubject := dp.config.Ports.Outputs[0].Subject

	if err := dp.natsClient.Publish(ctx, outputSubject, data); err != nil {
		return errors.WrapTransient(err, "Processor", "emitEntityState", fmt.Sprintf("publish to %s", outputSubject))
	}

	return nil
}

// recordError records an error for health reporting
func (dp *Processor) recordError(err error) {
	dp.mu.Lock()
	defer dp.mu.Unlock()

	dp.errorCount++
	dp.lastError = err.Error()
	dp.healthy = false
}

// extractSpecIDFromPath extracts a spec ID from a file path
func extractSpecIDFromPath(path string) string {
	// Remove "specs/" prefix and extension
	specName := path
	specName = trimPrefixAny(specName, "specs/", "../specs/", "./specs/")
	if idx := lastIndexAny(specName, "."); idx >= 0 {
		specName = specName[:idx]
	}
	return entity.NewEntityID("specs", "", specName)
}

// extractCodeIDFromPath extracts a code ID from a file path
func extractCodeIDFromPath(path string) string {
	// Use the file path as code entity ID
	codeName := path
	if idx := lastIndexAny(codeName, "."); idx >= 0 {
		codeName = codeName[:idx]
	}
	return entity.NewEntityID("code", "", codeName)
}

// extractDocNameFromPath extracts a doc name from a file path
func extractDocNameFromPath(path string) string {
	docName := path
	// Remove "docs/" prefix
	docName = trimPrefixAny(docName, "docs/", "../docs/", "./docs/")
	// Remove extension
	if idx := lastIndexAny(docName, "."); idx >= 0 {
		docName = docName[:idx]
	}
	return docName
}

// trimPrefixAny removes any of the given prefixes from the string
func trimPrefixAny(s string, prefixes ...string) string {
	for _, prefix := range prefixes {
		if len(s) >= len(prefix) && s[:len(prefix)] == prefix {
			return s[len(prefix):]
		}
	}
	return s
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
func (dp *Processor) Meta() component.Metadata {
	return component.Metadata{
		Name:        "docs",
		Type:        "processor",
		Description: "Parses documentation markdown files and extracts semantic entities",
		Version:     "1.0.0",
	}
}

// InputPorts returns the input ports that this component consumes from.
func (dp *Processor) InputPorts() []component.Port {
	ports := make([]component.Port, len(dp.config.Ports.Inputs))
	for i, input := range dp.config.Ports.Inputs {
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
func (dp *Processor) OutputPorts() []component.Port {
	ports := make([]component.Port, len(dp.config.Ports.Outputs))
	for i, output := range dp.config.Ports.Outputs {
		ports[i] = component.Port{
			Name:        output.Name,
			Direction:   component.DirectionOutput,
			Required:    true,
			Description: "Parsed doc entities",
			Config: component.NATSPort{
				Subject: output.Subject,
			},
		}
	}
	return ports
}

// ConfigSchema returns the JSON schema for component configuration.
func (dp *Processor) ConfigSchema() component.ConfigSchema {
	return component.ConfigSchema{
		Properties: map[string]component.PropertySchema{
			"extract_code_blocks": {
				Type:        "bool",
				Description: "Extract code blocks from markdown",
				Default:     true,
			},
			"link_detection": {
				Type:        "bool",
				Description: "Enable link and reference detection",
				Default:     true,
			},
			"parse_frontmatter": {
				Type:        "bool",
				Description: "Parse YAML frontmatter",
				Default:     true,
			},
		},
		Required: []string{},
	}
}

// Health returns the current health status of the component.
func (dp *Processor) Health() component.HealthStatus {
	dp.mu.RLock()
	defer dp.mu.RUnlock()

	var uptime time.Duration
	if !dp.startTime.IsZero() {
		uptime = time.Since(dp.startTime)
	}

	return component.HealthStatus{
		Healthy:    dp.healthy,
		LastCheck:  time.Now(),
		ErrorCount: dp.errorCount,
		LastError:  dp.lastError,
		Uptime:     uptime,
	}
}

// DataFlow returns metrics about message throughput and processing rates.
func (dp *Processor) DataFlow() component.FlowMetrics {
	dp.mu.RLock()
	defer dp.mu.RUnlock()

	var mps float64
	if !dp.startTime.IsZero() {
		elapsed := time.Since(dp.startTime).Seconds()
		if elapsed > 0 {
			mps = float64(dp.msgCount) / elapsed
		}
	}

	return component.FlowMetrics{
		MessagesPerSecond: mps,
		BytesPerSecond:    0, // Not tracked
		ErrorRate:         0,
		LastActivity:      time.Now(),
	}
}

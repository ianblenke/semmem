package decision

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/c360/semstreams/component"
	"github.com/c360/semstreams/graph"
	"github.com/c360/semstreams/natsclient"
	"github.com/c360/semmem/input/filewatcher"
	"github.com/nats-io/nats.go"
)

// Processor processes architectural decision record (ADR) files and creates entities
type Processor struct {
	config     Config
	natsClient *natsclient.Client
	logger     *slog.Logger

	// Component state
	state      component.State
	healthy    bool
	errorCount int
	lastError  string
	startTime  time.Time
	mu         sync.RWMutex

	// NATS subscription
	sub *nats.Subscription

	// Metrics
	decisionsProcessed int64
	entitiesCreated    int64
	edgesCreated       int64
}

// Config holds configuration for Processor
type Config struct {
	InputSubject  string `json:"input_subject"`  // Subject to receive file events
	OutputSubject string `json:"output_subject"` // Subject to emit entity states
	DecisionPrefix string `json:"decision_prefix"` // IRI prefix for decision entities

	// Feature flags
	DetectSpecRefs       bool `json:"detect_spec_refs"`
	DetectIssueRefs      bool `json:"detect_issue_refs"`
	DetectDiscussionRefs bool `json:"detect_discussion_refs"`
	DetectPRRefs         bool `json:"detect_pr_refs"`
	DetectSupersedes     bool `json:"detect_supersedes"`
}

// DefaultConfig returns default configuration
func DefaultConfig() Config {
	return Config{
		InputSubject:         "semmem.file_events.decisions",
		OutputSubject:        "semmem.entities.decisions",
		DecisionPrefix:       "org.semmem.docs.decisions",
		DetectSpecRefs:       true,
		DetectIssueRefs:      true,
		DetectDiscussionRefs: true,
		DetectPRRefs:         true,
		DetectSupersedes:     true,
	}
}

// ComponentDependencies are the dependencies required by Processor
type ComponentDependencies struct {
	NATSClient *natsclient.Client
	Logger     *slog.Logger
}

// NewProcessor creates a new Processor
func NewProcessor(cfg Config, deps ComponentDependencies) (*Processor, error) {
	if deps.NATSClient == nil {
		return nil, fmt.Errorf("NATS client is required")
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

// Initialize sets up the processor
func (dp *Processor) Initialize() error {
	dp.mu.Lock()
	defer dp.mu.Unlock()

	if dp.state != component.StateCreated {
		return fmt.Errorf("component already initialized")
	}

	dp.state = component.StateInitialized
	dp.logger.Info("Processor initialized",
		"input_subject", dp.config.InputSubject,
		"output_subject", dp.config.OutputSubject)

	return nil
}

// Start begins processing file events
func (dp *Processor) Start(ctx context.Context) error {
	dp.mu.Lock()
	if dp.state != component.StateInitialized {
		dp.mu.Unlock()
		return fmt.Errorf("component not initialized")
	}
	dp.state = component.StateStarted
	dp.startTime = time.Now()
	dp.mu.Unlock()

	dp.logger.Info("Processor starting")

	// Subscribe to file events
	sub, err := dp.natsClient.GetConnection().Subscribe(dp.config.InputSubject, func(msg *nats.Msg) {
		if err := dp.handleFileEvent(ctx, msg.Data); err != nil {
			dp.recordError(err)
			dp.logger.Error("Failed to handle file event", "error", err)
		}
	})
	if err != nil {
		return fmt.Errorf("failed to subscribe to %s: %w", dp.config.InputSubject, err)
	}

	dp.mu.Lock()
	dp.sub = sub
	dp.mu.Unlock()

	dp.logger.Info("Processor started")
	return nil
}

// Stop stops the processor
func (dp *Processor) Stop(timeout time.Duration) error {
	_ = timeout // Synchronous cleanup (unsubscribe) - no blocking ops

	dp.mu.Lock()
	defer dp.mu.Unlock()

	if dp.state != component.StateStarted {
		return nil // Already stopped
	}

	dp.logger.Info("Processor stopping")

	// Unsubscribe
	if dp.sub != nil {
		if err := dp.sub.Unsubscribe(); err != nil {
			dp.logger.Error("Failed to unsubscribe", "error", err)
		}
		dp.sub = nil
	}

	dp.state = component.StateStopped
	dp.logger.Info("Processor stopped",
		"decisions_processed", dp.decisionsProcessed,
		"entities_created", dp.entitiesCreated,
		"edges_created", dp.edgesCreated)

	return nil
}

// handleFileEvent processes a file event
func (dp *Processor) handleFileEvent(ctx context.Context, data []byte) error {
	var fileEvent filewatcher.FileEvent
	if err := json.Unmarshal(data, &fileEvent); err != nil {
		return fmt.Errorf("failed to unmarshal file event: %w", err)
	}

	dp.logger.Debug("Processing file event",
		"path", fileEvent.Path,
		"operation", fileEvent.Operation)

	// Handle delete operation
	if fileEvent.Operation == filewatcher.OperationDeleted {
		return dp.handleDelete(ctx, &fileEvent)
	}

	// Handle create/update operations
	return dp.processDecisionFile(ctx, &fileEvent)
}

// processDecisionFile parses a decision file and emits entity
func (dp *Processor) processDecisionFile(ctx context.Context, fileEvent *filewatcher.FileEvent) error {
	// Read file content
	content, err := os.ReadFile(fileEvent.Path)
	if err != nil {
		return fmt.Errorf("failed to read file %s: %w", fileEvent.Path, err)
	}

	// Convert ModTime to time.Time
	modTime := time.UnixMilli(fileEvent.ModTime)

	// Parse decision
	parsed, err := ParseDecision(content, fileEvent.Path, modTime)
	if err != nil {
		return fmt.Errorf("failed to parse decision %s: %w", fileEvent.Path, err)
	}

	// Create entity state
	entityState := dp.createEntityState(parsed)

	// Emit entity state
	if err := dp.emitEntityState(ctx, entityState); err != nil {
		return fmt.Errorf("failed to emit entity state: %w", err)
	}

	dp.mu.Lock()
	dp.decisionsProcessed++
	dp.entitiesCreated++
	dp.edgesCreated += int64(len(entityState.Edges))
	dp.mu.Unlock()

	dp.logger.Info("Processed decision",
		"id", entityState.Node.ID,
		"title", parsed.Entity.Title,
		"status", parsed.Entity.Status,
		"edges", len(entityState.Edges))

	return nil
}

// createEntityState creates an EntityState from parsed decision
func (dp *Processor) createEntityState(parsed *ParsedDecision) *graph.EntityState {
	// Generate entity ID
	entityID := fmt.Sprintf("%s.%s", dp.config.DecisionPrefix, parsed.Entity.ID)

	// Create node with properties
	node := graph.NodeProperties{
		ID:         entityID,
		Type:       "org.semmem.decision",
		Status:     graph.StatusActive,
		Properties: parsed.Entity.EntityProperties(),
	}

	// Create edges
	var edges []graph.Edge
	now := time.Now()

	// Edges to specs (affects relationship)
	if dp.config.DetectSpecRefs {
		for _, specRef := range parsed.SpecRefs {
			// Convert relative path to entity ID
			specID := dp.pathToEntityID(specRef, "specs")
			edges = append(edges, graph.Edge{
				ToEntityID: specID,
				EdgeType:   "affects",
				Weight:     1.0,
				CreatedAt:  now,
			})
		}
	}

	// Edges to issues (implementedBy relationship)
	if dp.config.DetectIssueRefs {
		for _, issueRef := range parsed.IssueRefs {
			issueID := fmt.Sprintf("org.semmem.github.issues.%s", issueRef)
			edges = append(edges, graph.Edge{
				ToEntityID: issueID,
				EdgeType:   "implementedBy",
				Weight:     1.0,
				CreatedAt:  now,
			})
		}
	}

	// Edges to discussions (references relationship)
	if dp.config.DetectDiscussionRefs {
		for _, discussionRef := range parsed.DiscussionRefs {
			discussionID := fmt.Sprintf("org.semmem.github.discussions.%s", discussionRef)
			edges = append(edges, graph.Edge{
				ToEntityID: discussionID,
				EdgeType:   "references",
				Weight:     1.0,
				CreatedAt:  now,
			})
		}
	}

	// Edges to PRs (documents relationship)
	if dp.config.DetectPRRefs {
		for _, prRef := range parsed.PRRefs {
			prID := fmt.Sprintf("org.semmem.github.prs.%s", prRef)
			edges = append(edges, graph.Edge{
				ToEntityID: prID,
				EdgeType:   "documents",
				Weight:     1.0,
				CreatedAt:  now,
			})
		}
	}

	// Supersedes edges
	if dp.config.DetectSupersedes {
		for _, supersedesID := range parsed.Supersedes {
			targetID := fmt.Sprintf("%s.%s", dp.config.DecisionPrefix, supersedesID)
			edges = append(edges, graph.Edge{
				ToEntityID: targetID,
				EdgeType:   "supersedes",
				Weight:     1.0,
				CreatedAt:  now,
			})
		}

		if parsed.SupersededBy != "" {
			targetID := fmt.Sprintf("%s.%s", dp.config.DecisionPrefix, parsed.SupersededBy)
			edges = append(edges, graph.Edge{
				ToEntityID: targetID,
				EdgeType:   "supersededBy",
				Weight:     1.0,
				CreatedAt:  now,
			})
		}
	}

	// Create entity state
	entityState := &graph.EntityState{
		Node:        node,
		Edges:       edges,
		MessageType: "semmem.entity.decision.v1",
		Version:     1,
		UpdatedAt:   parsed.Entity.LastModified,
	}

	return entityState
}

// handleDelete handles deletion of a decision file
func (dp *Processor) handleDelete(ctx context.Context, fileEvent *filewatcher.FileEvent) error {
	// Generate entity ID from file path
	decisionID := generateIDFromPath(fileEvent.Path)
	entityID := fmt.Sprintf("%s.%s", dp.config.DecisionPrefix, decisionID)

	// Create deletion event (empty entity state with the ID)
	entityState := &graph.EntityState{
		Node: graph.NodeProperties{
			ID:     entityID,
			Type:   "org.semmem.decision",
			Status: graph.StatusInactive,
			Properties: map[string]interface{}{
				"deleted": true,
			},
		},
		Edges:       []graph.Edge{},
		MessageType: "semmem.entity.decision.v1",
		Version:     1,
		UpdatedAt:   time.UnixMilli(fileEvent.ModTime),
	}

	if err := dp.emitEntityState(ctx, entityState); err != nil {
		return fmt.Errorf("failed to emit deletion event: %w", err)
	}

	dp.logger.Info("Processed decision deletion", "id", entityID)
	return nil
}

// emitEntityState publishes entity state to NATS
func (dp *Processor) emitEntityState(ctx context.Context, state *graph.EntityState) error {
	// Check if context is cancelled before publishing
	if ctx.Err() != nil {
		return ctx.Err()
	}

	data, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("failed to marshal entity state: %w", err)
	}

	if err := dp.natsClient.GetConnection().Publish(dp.config.OutputSubject, data); err != nil {
		return fmt.Errorf("failed to publish entity state: %w", err)
	}

	return nil
}

// pathToEntityID converts a relative file path to an entity ID
func (dp *Processor) pathToEntityID(path string, entityType string) string {
	// Extract base name without extension
	id := generateIDFromPath(path)
	return fmt.Sprintf("org.semmem.docs.%s.%s", entityType, id)
}

// recordError records an error
func (dp *Processor) recordError(err error) {
	dp.mu.Lock()
	defer dp.mu.Unlock()
	dp.errorCount++
	dp.lastError = err.Error()
}

// Discoverable interface implementation

// Meta returns component metadata including name, type, description, and version.
func (dp *Processor) Meta() component.Metadata {
	return component.Metadata{
		Name:        "decision",
		Type:        "processor",
		Description: "Processes architectural decision records (ADRs) and creates semantic entities",
		Version:     "1.0.0",
	}
}

// InputPorts returns the input ports that this component consumes from.
func (dp *Processor) InputPorts() []component.Port {
	return []component.Port{
		{
			Name:        "file_events",
			Direction:   component.DirectionInput,
			Required:    true,
			Description: "File events from FileWatcher",
			Config: component.NATSPort{
				Subject: dp.config.InputSubject,
			},
		},
	}
}

// OutputPorts returns the output ports that this component produces to.
func (dp *Processor) OutputPorts() []component.Port {
	return []component.Port{
		{
			Name:        "entity_states",
			Direction:   component.DirectionOutput,
			Required:    true,
			Description: "Decision entity states",
			Config: component.NATSPort{
				Subject: dp.config.OutputSubject,
			},
		},
	}
}

// ConfigSchema returns the JSON schema for component configuration.
func (dp *Processor) ConfigSchema() component.ConfigSchema {
	return component.ConfigSchema{
		Properties: map[string]component.PropertySchema{
			"input_subject": {
				Type:        "string",
				Description: "NATS subject for file events",
				Default:     "semmem.file_events.decisions",
			},
			"output_subject": {
				Type:        "string",
				Description: "NATS subject for entity states",
				Default:     "semmem.entities.decisions",
			},
			"decision_prefix": {
				Type:        "string",
				Description: "IRI prefix for decision entities",
				Default:     "org.semmem.docs.decisions",
			},
		},
		Required: []string{"input_subject", "output_subject"},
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

	var messagesPerSecond float64
	if !dp.startTime.IsZero() {
		elapsed := time.Since(dp.startTime).Seconds()
		if elapsed > 0 {
			messagesPerSecond = float64(dp.decisionsProcessed) / elapsed
		}
	}

	return component.FlowMetrics{
		MessagesPerSecond: messagesPerSecond,
		BytesPerSecond:    0, // Not tracked
		ErrorRate:         0, // Could calculate from errorCount
		LastActivity:      time.Now(),
	}
}

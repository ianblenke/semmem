package issue

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/c360/semmem/entity"
	"github.com/c360/semstreams/component"
	"github.com/c360/semstreams/errors"
	"github.com/c360/semstreams/natsclient"
	"github.com/nats-io/nats.go"
)

// ProcessorConfig configures the Processor.
type ProcessorConfig struct {
	InputSubject  string `json:"input_subject"`  // Subject to subscribe to (e.g., "issues.github.updated")
	OutputSubject string `json:"output_subject"` // Subject to publish relationships (e.g., "graph.events")
}

// Processor processes GitHub issues and extracts relationships.
type Processor struct {
	config     *ProcessorConfig
	natsClient *natsclient.Client
	logger     *slog.Logger
	sub        *nats.Subscription
	stopCh     chan struct{}

	// Observability
	state      component.State
	healthy    bool
	errorCount int
	lastError  string
	startTime  time.Time
	mu         sync.RWMutex // Protects state, healthy, errorCount, lastError, startTime, sub

	// Metrics
	issuesProcessed       int64 // Total issues processed
	relationshipsCreated  int64 // Relationships extracted and published
	unmarshalErrors       int64 // Issue unmarshal failures
	publishErrors         int64 // Relationship publish failures
}

// ComponentDependencies are the dependencies required by Processor
type ComponentDependencies struct {
	NATSClient *natsclient.Client
	Logger     *slog.Logger
}

// Ref represents a reference to another issue with relationship type.
type Ref struct {
	Number       int
	Relationship string
}

// Relationship represents a subject-predicate-object triple.
type Relationship struct {
	Subject   string `json:"subject"`
	Predicate string `json:"predicate"`
	Object    string `json:"object"`
}

// Regular expressions for reference detection
var (
	specRefRegex       = regexp.MustCompile(`(?:^|\s|` + "`" + `)docs/specs/([\w-]+\.md)`)
	implementsRegex    = regexp.MustCompile(`[Ii]mplements\s+#(\d+)`)
	fixesRegex         = regexp.MustCompile(`[Ff]ixes\s+#(\d+)`)
	blocksRegex        = regexp.MustCompile(`[Bb]locks\s+#(\d+)`)
	discussionRefRegex = regexp.MustCompile(`discussion\s+#(\d+)`)
)

// NewProcessor creates a new Processor.
func NewProcessor(config *ProcessorConfig, deps ComponentDependencies) *Processor {
	logger := deps.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return &Processor{
		config:     config,
		natsClient: deps.NATSClient,
		logger:     logger,
		stopCh:     make(chan struct{}),
	}
}

// Initialize sets up the processor.
func (p *Processor) Initialize(ctx context.Context) error {
	// Check if context is already cancelled before initializing
	if ctx.Err() != nil {
		return ctx.Err()
	}

	// Initialize observability
	p.mu.Lock()
	p.state = component.StateInitialized
	p.healthy = true
	p.errorCount = 0
	p.lastError = ""
	p.mu.Unlock()

	return nil
}

// Start begins processing issues.
func (p *Processor) Start(ctx context.Context) error {
	nc := p.natsClient.GetConnection()

	// Subscribe to input subject
	sub, err := nc.Subscribe(p.config.InputSubject, p.handleIssue)
	if err != nil {
		return errors.WrapTransient(err, "Processor", "Start",
			fmt.Sprintf("subscribing to %s", p.config.InputSubject))
	}

	p.mu.Lock()
	p.sub = sub
	p.state = component.StateStarted
	p.healthy = true
	p.startTime = time.Now()
	p.mu.Unlock()

	// Wait for either context cancellation or explicit stop signal
	select {
	case <-ctx.Done():
		// Context cancelled - clean up and return context error
		p.logger.Info("Processor context cancelled, shutting down")
		p.mu.Lock()
		if p.sub != nil {
			p.sub.Unsubscribe()
		}
		p.mu.Unlock()
		return ctx.Err()
	case <-p.stopCh:
		// Explicit stop requested
		return nil
	}
}

// Stop stops the processor with graceful shutdown.
// Respects the provided context for shutdown timeout.
func (p *Processor) Stop(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Signal stop channel (non-blocking in case already closed)
	select {
	case <-p.stopCh:
		// Already closed
	default:
		close(p.stopCh)
	}

	// Unsubscribe with context timeout awareness
	if p.sub != nil {
		// Create a goroutine to unsubscribe, respect context deadline
		done := make(chan error, 1)
		go func() {
			done <- p.sub.Unsubscribe()
		}()

		select {
		case err := <-done:
			if err != nil {
				return errors.WrapTransient(err, "Processor", "Stop", "unsubscribing from NATS")
			}
		case <-ctx.Done():
			// Context deadline exceeded during shutdown
			p.logger.Warn("Processor Stop timed out waiting for unsubscribe", "error", ctx.Err())
			return ctx.Err()
		}
	}

	return nil
}

// handleIssue processes a single issue event.
func (p *Processor) handleIssue(msg *nats.Msg) {
	// Track issue processing
	atomic.AddInt64(&p.issuesProcessed, 1)

	var issueEntity entity.IssueEntity
	if err := json.Unmarshal(msg.Data, &issueEntity); err != nil {
		atomic.AddInt64(&p.unmarshalErrors, 1)
		p.mu.Lock()
		p.errorCount++
		p.lastError = err.Error()
		p.mu.Unlock()
		p.logger.Error("Failed to unmarshal issue", "error", err, "data_size", len(msg.Data))
		return
	}

	// Extract relationships from issue body
	relationships := p.createRelationships(&issueEntity)

	// Publish each relationship
	nc := p.natsClient.GetConnection()
	for _, rel := range relationships {
		data, err := json.Marshal(rel)
		if err != nil {
			p.logger.Error("Failed to marshal relationship", "error", err, "subject", rel.Subject, "predicate", rel.Predicate)
			continue
		}

		if err := nc.Publish(p.config.OutputSubject, data); err != nil {
			atomic.AddInt64(&p.publishErrors, 1)
			p.mu.Lock()
			p.errorCount++
			p.lastError = err.Error()
			p.mu.Unlock()
			p.logger.Warn("Failed to publish relationship", "error", err, "subject", rel.Subject, "output_subject", p.config.OutputSubject)
		} else {
			// Track successful publication
			atomic.AddInt64(&p.relationshipsCreated, 1)
		}
	}
}

// createRelationships extracts all relationships from an issue.
func (p *Processor) createRelationships(issue *entity.IssueEntity) []Relationship {
	var relationships []Relationship

	// Extract spec references
	specRefs := p.extractSpecReferences(issue.Body)
	for _, specPath := range specRefs {
		// Convert path to entity ID: docs/specs/auth.md -> org.semmem.specs.auth.md
		specID := "org.semmem.specs." + strings.TrimPrefix(specPath, "docs/specs/")
		relationships = append(relationships, Relationship{
			Subject:   issue.EntityID,
			Predicate: "implements",
			Object:    specID,
		})
	}

	// Extract issue references
	issueRefs := p.extractReferences(issue.Body)
	for _, ref := range issueRefs {
		relationships = append(relationships, Relationship{
			Subject:   issue.EntityID,
			Predicate: ref.Relationship,
			Object:    fmt.Sprintf("org.semmem.github.issues.%d", ref.Number),
		})
	}

	// Extract discussion references
	discussionRefs := p.extractDiscussionReferences(issue.Body)
	for _, discussionNum := range discussionRefs {
		relationships = append(relationships, Relationship{
			Subject:   issue.EntityID,
			Predicate: "references",
			Object:    fmt.Sprintf("org.semmem.github.discussions.%d", discussionNum),
		})
	}

	return relationships
}

// extractSpecReferences finds all spec file references in text.
func (p *Processor) extractSpecReferences(text string) []string {
	matches := specRefRegex.FindAllStringSubmatch(text, -1)
	refs := []string{} // Initialize to empty slice, not nil
	seen := make(map[string]bool)

	for _, match := range matches {
		if len(match) > 1 {
			specPath := "docs/specs/" + match[1]
			if !seen[specPath] {
				refs = append(refs, specPath)
				seen[specPath] = true
			}
		}
	}

	return refs
}

// extractReferences finds all issue references with relationships.
func (p *Processor) extractReferences(text string) []Ref {
	refs := []Ref{} // Initialize to empty slice, not nil
	seen := make(map[string]bool)

	// Check for "Implements #N"
	matches := implementsRegex.FindAllStringSubmatch(text, -1)
	for _, match := range matches {
		if len(match) > 1 {
			num, _ := strconv.Atoi(match[1])
			key := fmt.Sprintf("implements-%d", num)
			if !seen[key] {
				refs = append(refs, Ref{Number: num, Relationship: "implements"})
				seen[key] = true
			}
		}
	}

	// Check for "Fixes #N"
	matches = fixesRegex.FindAllStringSubmatch(text, -1)
	for _, match := range matches {
		if len(match) > 1 {
			num, _ := strconv.Atoi(match[1])
			key := fmt.Sprintf("fixes-%d", num)
			if !seen[key] {
				refs = append(refs, Ref{Number: num, Relationship: "fixes"})
				seen[key] = true
			}
		}
	}

	// Check for "Blocks #N"
	matches = blocksRegex.FindAllStringSubmatch(text, -1)
	for _, match := range matches {
		if len(match) > 1 {
			num, _ := strconv.Atoi(match[1])
			key := fmt.Sprintf("blocks-%d", num)
			if !seen[key] {
				refs = append(refs, Ref{Number: num, Relationship: "blocks"})
				seen[key] = true
			}
		}
	}

	return refs
}

// extractDiscussionReferences finds all discussion references.
func (p *Processor) extractDiscussionReferences(text string) []int {
	matches := discussionRefRegex.FindAllStringSubmatch(text, -1)
	refs := []int{} // Initialize to empty slice, not nil
	seen := make(map[int]bool)

	for _, match := range matches {
		if len(match) > 1 {
			num, _ := strconv.Atoi(match[1])
			if !seen[num] {
				refs = append(refs, num)
				seen[num] = true
			}
		}
	}

	return refs
}

// Meta returns component metadata.
func (p *Processor) Meta() component.Metadata {
	return component.Metadata{
		Name:        "issue",
		Type:        "processor",
		Description: "Processes GitHub issues and extracts relationships",
		Version:     "1.0.0",
	}
}

// InputPorts returns the input ports that this component consumes from.
func (p *Processor) InputPorts() []component.Port {
	return []component.Port{
		{
			Name:        "issue_events",
			Direction:   component.DirectionInput,
			Required:    true,
			Description: "GitHub issue events",
			Config: component.NATSPort{
				Subject: p.config.InputSubject,
			},
		},
	}
}

// OutputPorts returns the output ports that this component produces to.
func (p *Processor) OutputPorts() []component.Port {
	return []component.Port{
		{
			Name:        "relationships",
			Direction:   component.DirectionOutput,
			Required:    true,
			Description: "Extracted issue relationships",
			Config: component.NATSPort{
				Subject: p.config.OutputSubject,
			},
		},
	}
}

// Health returns the current health status of the component.
func (p *Processor) Health() component.HealthStatus {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var uptime time.Duration
	if !p.startTime.IsZero() {
		uptime = time.Since(p.startTime)
	}

	return component.HealthStatus{
		Healthy:    p.healthy,
		LastCheck:  time.Now(),
		ErrorCount: p.errorCount,
		LastError:  p.lastError,
		Uptime:     uptime,
	}
}

// DataFlow returns metrics about message throughput and processing rates.
func (p *Processor) DataFlow() component.FlowMetrics {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var messagesPerSecond float64
	if !p.startTime.IsZero() {
		elapsed := time.Since(p.startTime).Seconds()
		if elapsed > 0 {
			messagesPerSecond = float64(atomic.LoadInt64(&p.issuesProcessed)) / elapsed
		}
	}

	return component.FlowMetrics{
		MessagesPerSecond: messagesPerSecond,
		BytesPerSecond:    0, // Not tracked
		ErrorRate:         0, // Could calculate from errorCount
		LastActivity:      time.Now(),
	}
}

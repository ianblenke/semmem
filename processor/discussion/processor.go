package discussion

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
	githubtest "github.com/c360/semmem/test/github"
	"github.com/c360/semstreams/component"
	"github.com/c360/semstreams/errors"
	"github.com/c360/semstreams/natsclient"
	"github.com/nats-io/nats.go"
)

// ProcessorConfig configures the discussion processor.
type ProcessorConfig struct {
	InputSubject  string `json:"input_subject"`  // NATS subject to subscribe to (e.g., discussions.github.updated)
	OutputSubject string `json:"output_subject"` // NATS subject to publish events to (e.g., graph.events)
}

// Processor processes GitHub discussions and extracts relationships.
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
	discussionsProcessed  int64 // Total discussions processed
	relationshipsCreated  int64 // Relationships extracted and published
	unmarshalErrors       int64 // Discussion unmarshal failures
	publishErrors         int64 // Relationship publish failures
}

// ComponentDependencies are the dependencies required by Processor
type ComponentDependencies struct {
	NATSClient *natsclient.Client
	Logger     *slog.Logger
}

// Relationship represents a subject-predicate-object triple.
type Relationship struct {
	Subject   string `json:"subject"`
	Predicate string `json:"predicate"`
	Object    string `json:"object"`
}

// Regular expressions for reference detection
var (
	specRefRegex  = regexp.MustCompile(`(?:^|\s|` + "`" + `)docs/specs/([\w-]+\.md)`)
	issueRefRegex = regexp.MustCompile(`#(\d+)`)
	prRefRegex    = regexp.MustCompile(`PR\s+#(\d+)`)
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

// Start begins processing discussions from NATS.
func (p *Processor) Start(ctx context.Context) error {
	conn := p.natsClient.GetConnection()

	// Subscribe to input subject
	sub, err := conn.Subscribe(p.config.InputSubject, func(msg *nats.Msg) {
		p.handleDiscussion(msg)
	})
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

// handleDiscussion processes a discussion event message.
func (p *Processor) handleDiscussion(msg *nats.Msg) {
	// Track discussion processing
	atomic.AddInt64(&p.discussionsProcessed, 1)

	var discussionEntity entity.DiscussionEntity
	if err := json.Unmarshal(msg.Data, &discussionEntity); err != nil {
		atomic.AddInt64(&p.unmarshalErrors, 1)
		p.mu.Lock()
		p.errorCount++
		p.lastError = err.Error()
		p.mu.Unlock()
		p.logger.Error("Failed to unmarshal discussion entity",
			"error", err,
			"data_size", len(msg.Data))
		return
	}

	// Extract relationships from discussion body
	relationships := p.createRelationships(&discussionEntity)

	// Publish each relationship as a graph event
	conn := p.natsClient.GetConnection()
	for _, rel := range relationships {
		data, err := json.Marshal(rel)
		if err != nil {
			p.logger.Error("Failed to marshal relationship",
				"error", err,
				"subject", rel.Subject,
				"predicate", rel.Predicate)
			continue
		}

		if err := conn.Publish(p.config.OutputSubject, data); err != nil {
			atomic.AddInt64(&p.publishErrors, 1)
			p.mu.Lock()
			p.errorCount++
			p.lastError = err.Error()
			p.mu.Unlock()
			p.logger.Warn("Failed to publish relationship",
				"error", err,
				"subject", rel.Subject,
				"output_subject", p.config.OutputSubject)
		} else {
			// Track successful publication
			atomic.AddInt64(&p.relationshipsCreated, 1)
		}
	}
}

// extractSpecReferences extracts spec file references from text.
func (p *Processor) extractSpecReferences(body string) []string {
	refs := []string{} // Initialize to empty slice, not nil

	matches := specRefRegex.FindAllStringSubmatch(body, -1)
	for _, match := range matches {
		if len(match) > 1 {
			specPath := "docs/specs/" + match[1]
			// Deduplicate
			found := false
			for _, existing := range refs {
				if existing == specPath {
					found = true
					break
				}
			}
			if !found {
				refs = append(refs, specPath)
			}
		}
	}

	return refs
}

// extractIssueReferences extracts issue references from text (e.g., #42).
func (p *Processor) extractIssueReferences(body string) []int {
	refs := []int{}

	matches := issueRefRegex.FindAllStringSubmatch(body, -1)
	for _, match := range matches {
		if len(match) > 1 {
			num, err := strconv.Atoi(match[1])
			if err != nil {
				continue
			}

			// Deduplicate
			found := false
			for _, existing := range refs {
				if existing == num {
					found = true
					break
				}
			}
			if !found {
				refs = append(refs, num)
			}
		}
	}

	return refs
}

// extractPRReferences extracts PR references from text (e.g., PR #123).
// Also captures subsequent numbers after "PR #" in patterns like "PR #123 and #124"
func (p *Processor) extractPRReferences(body string) []int {
	refs := []int{}

	// First, find explicit "PR #" patterns
	matches := prRefRegex.FindAllStringSubmatch(body, -1)
	for _, match := range matches {
		if len(match) > 1 {
			num, err := strconv.Atoi(match[1])
			if err != nil {
				continue
			}

			// Deduplicate
			found := false
			for _, existing := range refs {
				if existing == num {
					found = true
					break
				}
			}
			if !found {
				refs = append(refs, num)
			}
		}
	}

	// Then find patterns like "PR #123 and #124"
	// Look for "PR #123" followed by "and/or/#" and another number
	contextualPRRegex := regexp.MustCompile(`PR\s+#\d+(?:\s+(?:and|or|,)\s+#(\d+))+`)
	contextMatches := contextualPRRegex.FindAllString(body, -1)
	for _, contextMatch := range contextMatches {
		// Extract all numbers from this match
		numRegex := regexp.MustCompile(`#(\d+)`)
		nums := numRegex.FindAllStringSubmatch(contextMatch, -1)
		for _, numMatch := range nums {
			if len(numMatch) > 1 {
				num, err := strconv.Atoi(numMatch[1])
				if err != nil {
					continue
				}

				// Deduplicate
				found := false
				for _, existing := range refs {
					if existing == num {
						found = true
						break
					}
				}
				if !found {
					refs = append(refs, num)
				}
			}
		}
	}

	return refs
}

// createRelationships creates relationships from discussion entity.
func (p *Processor) createRelationships(discussionEntity *entity.DiscussionEntity) []Relationship {
	var relationships []Relationship

	// Extract spec references
	specRefs := p.extractSpecReferences(discussionEntity.Body)
	for _, specPath := range specRefs {
		// Convert path to entity ID
		specID := "org.semmem.specs." + strings.TrimPrefix(specPath, "docs/specs/")
		relationships = append(relationships, Relationship{
			Subject:   discussionEntity.EntityID,
			Predicate: "references",
			Object:    specID,
		})
	}

	// Extract PR references first
	prRefs := p.extractPRReferences(discussionEntity.Body)
	prRefMap := make(map[int]bool)
	for _, prNum := range prRefs {
		prRefMap[prNum] = true
		prID := fmt.Sprintf("org.semmem.github.prs.%d", prNum)
		relationships = append(relationships, Relationship{
			Subject:   discussionEntity.EntityID,
			Predicate: "references",
			Object:    prID,
		})
	}

	// Extract issue references, excluding those that are PR references
	issueRefs := p.extractIssueReferences(discussionEntity.Body)
	for _, issueNum := range issueRefs {
		// Skip if this number is already a PR reference
		if prRefMap[issueNum] {
			continue
		}

		issueID := fmt.Sprintf("org.semmem.github.issues.%d", issueNum)
		relationships = append(relationships, Relationship{
			Subject:   discussionEntity.EntityID,
			Predicate: "references",
			Object:    issueID,
		})
	}

	return relationships
}

// extractComments extracts comments from a GitHub discussion GraphQL response.
func (p *Processor) extractComments(discussion *githubtest.Discussion, discussionID string) []entity.DiscussionCommentEntity {
	var comments []entity.DiscussionCommentEntity

	for _, comment := range discussion.Comments.Nodes {
		createdAt, _ := time.Parse(time.RFC3339, comment.CreatedAt)

		commentEntity := entity.DiscussionCommentEntity{
			EntityID:         fmt.Sprintf("%s.comments.%s", discussionID, comment.ID),
			Type:             string(entity.TypeDiscussionComment),
			ParentDiscussion: discussionID,
			Body:             comment.Body,
			Author:           comment.Author.Login,
			IsAnswer:         comment.IsAnswer,
			CreatedAt:        createdAt.Unix(),
			ExternalURL:      comment.URL,
		}

		comments = append(comments, commentEntity)
	}

	return comments
}

// createAnswerRelationship creates an "answered_by" relationship if comment is an answer.
func (p *Processor) createAnswerRelationship(discussionEntity *entity.DiscussionEntity, commentEntity *entity.DiscussionCommentEntity) *Relationship {
	if !commentEntity.IsAnswer {
		return nil
	}

	return &Relationship{
		Subject:   discussionEntity.EntityID,
		Predicate: "answered_by",
		Object:    commentEntity.EntityID,
	}
}

// Meta returns component metadata.
func (p *Processor) Meta() component.Metadata {
	return component.Metadata{
		Name:        "discussion",
		Type:        "processor",
		Description: "Processes GitHub discussions and extracts relationships",
		Version:     "1.0.0",
	}
}

// InputPorts returns the input ports that this component consumes from.
func (p *Processor) InputPorts() []component.Port {
	return []component.Port{
		{
			Name:        "discussion_events",
			Direction:   component.DirectionInput,
			Required:    true,
			Description: "GitHub discussion events",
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
			Description: "Extracted discussion relationships",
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
			messagesPerSecond = float64(atomic.LoadInt64(&p.discussionsProcessed)) / elapsed
		}
	}

	return component.FlowMetrics{
		MessagesPerSecond: messagesPerSecond,
		BytesPerSecond:    0, // Not tracked
		ErrorRate:         0, // Could calculate from errorCount
		LastActivity:      time.Now(),
	}
}

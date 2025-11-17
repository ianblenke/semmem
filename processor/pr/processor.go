package pr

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

// ProcessorConfig configures the PR processor.
type ProcessorConfig struct {
	InputSubject  string `json:"input_subject"`  // NATS subject to subscribe to (e.g., prs.github.updated)
	OutputSubject string `json:"output_subject"` // NATS subject to publish events to (e.g., graph.events)
}

// Processor processes GitHub pull requests and extracts relationships.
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
	prsProcessed         int64 // Total PRs processed
	relationshipsCreated int64 // Relationships extracted and published
	unmarshalErrors      int64 // PR unmarshal failures
	publishErrors        int64 // Relationship publish failures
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
	specRefRegex       = regexp.MustCompile(`(?:^|\s|` + "`" + `)docs/specs/([\w-]+\.md)`)
	fixesRegex         = regexp.MustCompile(`[Ff]ixes\s+#(\d+)`)
	closesRegex        = regexp.MustCompile(`[Cc]loses\s+#(\d+)`)
	implementsRegex    = regexp.MustCompile(`[Ii]mplements\s+#(\d+)`)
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

// Initialize sets up the processor with NATS client.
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

// Start begins processing PRs from NATS.
// Blocks until context is cancelled or Stop() is called.
func (p *Processor) Start(ctx context.Context) error {
	conn := p.natsClient.GetConnection()

	// Subscribe to input subject
	sub, err := conn.Subscribe(p.config.InputSubject, func(msg *nats.Msg) {
		p.handlePR(msg)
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

// handlePR processes a PR event message.
func (p *Processor) handlePR(msg *nats.Msg) {
	// Track PR processing
	atomic.AddInt64(&p.prsProcessed, 1)

	var prEntity entity.PREntity
	if err := json.Unmarshal(msg.Data, &prEntity); err != nil {
		atomic.AddInt64(&p.unmarshalErrors, 1)
		p.mu.Lock()
		p.errorCount++
		p.lastError = err.Error()
		p.mu.Unlock()
		p.logger.Error("Failed to unmarshal PR entity", "error", err, "data_size", len(msg.Data))
		return
	}

	// Extract relationships from PR body
	relationships := p.createRelationships(&prEntity)

	// Publish each relationship as a graph event
	conn := p.natsClient.GetConnection()
	for _, rel := range relationships {
		data, err := json.Marshal(rel)
		if err != nil {
			p.logger.Error("Failed to marshal relationship", "error", err, "subject", rel.Subject, "predicate", rel.Predicate)
			continue
		}

		if err := conn.Publish(p.config.OutputSubject, data); err != nil {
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

// extractIssueReferences extracts issue references from text.
// Supports: Fixes #42, Closes #15, Implements #42
// Returns issues in order of first appearance in the text.
func (p *Processor) extractIssueReferences(body string) []int {
	type issueMatch struct {
		number int
		index  int
	}

	seen := make(map[int]bool)
	var matches []issueMatch

	// Extract from all patterns, tracking position
	patterns := []*regexp.Regexp{fixesRegex, closesRegex, implementsRegex}
	for _, pattern := range patterns {
		indexes := pattern.FindAllStringIndex(body, -1)
		submatches := pattern.FindAllStringSubmatch(body, -1)

		for i, match := range submatches {
			if len(match) > 1 {
				num, err := strconv.Atoi(match[1])
				if err != nil {
					continue
				}

				if !seen[num] {
					seen[num] = true
					matches = append(matches, issueMatch{
						number: num,
						index:  indexes[i][0],
					})
				}
			}
		}
	}

	// Sort by position in text
	for i := 0; i < len(matches); i++ {
		for j := i + 1; j < len(matches); j++ {
			if matches[j].index < matches[i].index {
				matches[i], matches[j] = matches[j], matches[i]
			}
		}
	}

	// Extract numbers in order
	refs := make([]int, 0, len(matches))
	for _, match := range matches {
		refs = append(refs, match.number)
	}

	return refs
}

// extractDiscussionReferences extracts discussion references from text.
func (p *Processor) extractDiscussionReferences(body string) []int {
	refs := []int{}

	matches := discussionRefRegex.FindAllStringSubmatch(body, -1)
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

// createRelationships creates relationships from PR entity.
func (p *Processor) createRelationships(prEntity *entity.PREntity) []Relationship {
	var relationships []Relationship

	// Extract spec references
	specRefs := p.extractSpecReferences(prEntity.Body)
	for _, specPath := range specRefs {
		// Convert path to entity ID
		specID := "org.semmem.specs." + strings.TrimPrefix(specPath, "docs/specs/")
		relationships = append(relationships, Relationship{
			Subject:   prEntity.EntityID,
			Predicate: "implements",
			Object:    specID,
		})
	}

	// Extract issue references with different predicates
	// Track which predicate was used for each issue
	issuePredicates := make(map[int]string)

	// Fixes patterns
	fixesMatches := fixesRegex.FindAllStringSubmatch(prEntity.Body, -1)
	for _, match := range fixesMatches {
		if len(match) > 1 {
			num, _ := strconv.Atoi(match[1])
			if _, exists := issuePredicates[num]; !exists {
				issuePredicates[num] = "fixes"
			}
		}
	}

	// Closes patterns
	closesMatches := closesRegex.FindAllStringSubmatch(prEntity.Body, -1)
	for _, match := range closesMatches {
		if len(match) > 1 {
			num, _ := strconv.Atoi(match[1])
			if _, exists := issuePredicates[num]; !exists {
				issuePredicates[num] = "fixes" // Treat "closes" as "fixes"
			}
		}
	}

	// Implements patterns
	implementsMatches := implementsRegex.FindAllStringSubmatch(prEntity.Body, -1)
	for _, match := range implementsMatches {
		if len(match) > 1 {
			num, _ := strconv.Atoi(match[1])
			if _, exists := issuePredicates[num]; !exists {
				issuePredicates[num] = "implements"
			}
		}
	}

	// Create relationships with appropriate predicates
	for issueNum, predicate := range issuePredicates {
		issueID := fmt.Sprintf("org.semmem.github.issues.%d", issueNum)
		relationships = append(relationships, Relationship{
			Subject:   prEntity.EntityID,
			Predicate: predicate,
			Object:    issueID,
		})
	}

	// Extract discussion references
	discussionRefs := p.extractDiscussionReferences(prEntity.Body)
	for _, discussionNum := range discussionRefs {
		discussionID := fmt.Sprintf("org.semmem.github.discussions.%d", discussionNum)
		relationships = append(relationships, Relationship{
			Subject:   prEntity.EntityID,
			Predicate: "references",
			Object:    discussionID,
		})
	}

	return relationships
}

// GitHubPullRequest is a simplified structure for extracting reviews.
type GitHubPullRequest struct {
	Reviews []GitHubPRReview `json:"reviews"`
}

// GitHubPRReview represents a code review.
type GitHubPRReview struct {
	ID          int    `json:"id"`
	User        struct {
		Login string `json:"login"`
	} `json:"user"`
	Body        string `json:"body"`
	State       string `json:"state"`
	SubmittedAt string `json:"submitted_at"`
	HTMLURL     string `json:"html_url"`
}

// extractReviews extracts reviews from a GitHub PR.
func (p *Processor) extractReviews(pr *GitHubPullRequest, prID string) []entity.PRReviewEntity {
	var reviews []entity.PRReviewEntity

	for _, review := range pr.Reviews {
		createdAt, _ := time.Parse(time.RFC3339, review.SubmittedAt)

		reviewEntity := entity.PRReviewEntity{
			EntityID:    fmt.Sprintf("%s.reviews.%d", prID, review.ID),
			Type:        string(entity.TypePRReview),
			ReviewID:    fmt.Sprintf("%d", review.ID),
			ParentPR:    prID,
			Author:      review.User.Login,
			State:       review.State,
			CreatedAt:   createdAt.Unix(),
			Body:        review.Body,
			ExternalURL: review.HTMLURL,
		}

		reviews = append(reviews, reviewEntity)
	}

	return reviews
}

// createReviewRelationship creates a "reviewed_by" relationship.
func (p *Processor) createReviewRelationship(prEntity *entity.PREntity, reviewEntity *entity.PRReviewEntity) *Relationship {
	return &Relationship{
		Subject:   prEntity.EntityID,
		Predicate: "reviewed_by",
		Object:    reviewEntity.EntityID,
	}
}

// createApprovalRelationship creates an "approved_by" relationship for approved reviews.
func (p *Processor) createApprovalRelationship(prEntity *entity.PREntity, reviewEntity *entity.PRReviewEntity) *Relationship {
	if reviewEntity.State != "APPROVED" {
		return nil
	}

	// Create a user entity ID for the approver
	userID := fmt.Sprintf("org.semmem.github.users.%s", reviewEntity.Author)

	return &Relationship{
		Subject:   prEntity.EntityID,
		Predicate: "approved_by",
		Object:    userID,
	}
}

// Meta returns component metadata.
func (p *Processor) Meta() component.Metadata {
	return component.Metadata{
		Name:        "pr",
		Type:        "processor",
		Description: "Processes GitHub pull requests and extracts relationships",
		Version:     "1.0.0",
	}
}

// InputPorts returns the input ports that this component consumes from.
func (p *Processor) InputPorts() []component.Port {
	return []component.Port{
		{
			Name:        "pr_events",
			Direction:   component.DirectionInput,
			Required:    true,
			Description: "GitHub PR events",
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
			Description: "Extracted PR relationships",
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
			messagesPerSecond = float64(atomic.LoadInt64(&p.prsProcessed)) / elapsed
		}
	}

	return component.FlowMetrics{
		MessagesPerSecond: messagesPerSecond,
		BytesPerSecond:    0, // Not tracked
		ErrorRate:         0, // Could calculate from errorCount
		LastActivity:      time.Now(),
	}
}

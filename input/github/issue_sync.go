package github

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/c360/semmem/entity"
	githubclient "github.com/c360/semmem/github"
	"github.com/c360/semstreams/component"
	"github.com/c360/semstreams/errors"
	"github.com/c360/semstreams/natsclient"
	"github.com/nats-io/nats.go/jetstream"
)

// IssueSyncConfig configures the GitHub Issue sync component.
type IssueSyncConfig struct {
	Owner               string `json:"owner"`                 // GitHub owner/org
	Repo                string `json:"repo"`                  // GitHub repository
	PollIntervalSeconds int    `json:"poll_interval_seconds"` // Polling interval
	GitHubAPIURL        string `json:"github_api_url"`        // GitHub API base URL (default: https://api.github.com)
	GitHubToken         string `json:"github_token"`          // GitHub personal access token
	OutputSubject       string `json:"output_subject"`        // NATS subject for events (default: issues.github.updated)
}

// ComponentDependencies are the dependencies required by IssueSync
type ComponentDependencies struct {
	GitHubClient githubclient.Client
	NATSClient   *natsclient.Client
	Logger       *slog.Logger
}

// IssueSync polls GitHub Issues API and emits events.
type IssueSync struct {
	config       *IssueSyncConfig
	githubClient githubclient.Client
	natsClient   *natsclient.Client
	logger       *slog.Logger
	kv           jetstream.KeyValue
	stopCh       chan struct{}

	// Observability
	state      component.State
	healthy    bool
	errorCount int
	lastError  string
	startTime  time.Time
	mu         sync.RWMutex // Protects state, healthy, errorCount, lastError, startTime

	// Metrics
	issuesSynced  int64 // Total issues synced from GitHub
	syncErrors    int64 // Poll failures
	apiCallErrors int64 // GitHub API call failures
	publishErrors int64 // NATS publish failures
}

// NewIssueSync creates a new IssueSync component.
func NewIssueSync(config *IssueSyncConfig, deps ComponentDependencies) *IssueSync {
	logger := deps.Logger
	if logger == nil {
		logger = slog.Default()
	}

	// Set defaults
	if config.OutputSubject == "" {
		config.OutputSubject = "issues.github.updated"
	}
	if config.PollIntervalSeconds == 0 {
		config.PollIntervalSeconds = 300 // 5 minutes default
	}

	return &IssueSync{
		config:       config,
		githubClient: deps.GitHubClient,
		natsClient:   deps.NATSClient,
		logger:       logger,
		stopCh:       make(chan struct{}),
	}
}

// Initialize sets up the component (NATS connection, KV bucket).
func (g *IssueSync) Initialize(ctx context.Context) error {
	// Initialize observability
	g.mu.Lock()
	g.state = component.StateInitialized
	g.healthy = true
	g.errorCount = 0
	g.lastError = ""
	g.mu.Unlock()

	// Create KV bucket for sync state using natsclient
	kv, err := g.natsClient.CreateKeyValueBucket(ctx, jetstream.KeyValueConfig{
		Bucket:      "github_issue_sync_state",
		Description: "Tracks GitHub Issue sync state",
	})
	if err != nil {
		return errors.WrapTransient(err, "IssueSync", "Initialize", "create KV bucket")
	}
	g.kv = kv

	return nil
}

// Start begins polling GitHub Issues API.
func (g *IssueSync) Start(ctx context.Context) error {
	g.mu.Lock()
	g.state = component.StateStarted
	g.healthy = true
	g.startTime = time.Now()
	g.mu.Unlock()

	ticker := time.NewTicker(time.Duration(g.config.PollIntervalSeconds) * time.Second)
	defer ticker.Stop()

	// Do initial poll immediately
	if err := g.pollOnce(ctx); err != nil {
		// Log error but don't stop - continue with periodic polling
		g.logger.Warn("Initial poll failed", "error", err)
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-g.stopCh:
			return nil
		case <-ticker.C:
			if err := g.pollOnce(ctx); err != nil {
				g.logger.Warn("Poll failed", "error", err)
				// Continue polling despite errors
			}
		}
	}
}

// Stop stops the component.
// Context is accepted for interface compatibility but not needed for this simple shutdown.
func (g *IssueSync) Stop(ctx context.Context) error {
	_ = ctx // Acknowledged - no blocking operations to cancel

	// Non-blocking close
	select {
	case <-g.stopCh:
		// Already closed
	default:
		close(g.stopCh)
	}
	return nil
}

// pollOnce fetches issues from GitHub and emits events.
func (g *IssueSync) pollOnce(ctx context.Context) error {
	// Get last sync timestamp from KV
	stateKey := fmt.Sprintf("%s/%s/last_sync", g.config.Owner, g.config.Repo)
	lastSync, err := g.getLastSync(ctx, stateKey)
	if err != nil {
		atomic.AddInt64(&g.syncErrors, 1)
		g.mu.Lock()
		g.errorCount++
		g.lastError = err.Error()
		g.mu.Unlock()
		return errors.WrapTransient(err, "IssueSync", "pollOnce", "get last sync state")
	}

	// Build list options with optional 'since' parameter
	opts := githubclient.ListOptions{
		PerPage: 100, // Max per page
	}
	if lastSync != nil && lastSync.LastSyncISO != "" {
		opts.Since = lastSync.LastSyncISO
	}

	// Fetch issues from GitHub using centralized client
	issues, err := g.githubClient.ListIssues(ctx, opts)
	if err != nil {
		atomic.AddInt64(&g.syncErrors, 1)
		g.mu.Lock()
		g.errorCount++
		g.lastError = err.Error()
		g.mu.Unlock()
		return errors.WrapTransient(err, "IssueSync", "pollOnce", "fetch issues from GitHub API")
	}

	// Emit events for each issue
	for _, issue := range issues {
		if err := g.emitIssueEvent(issue); err != nil {
			g.logger.Warn("Failed to emit event for issue", "issue_number", issue.Number, "error", err)
		} else {
			// Track successful sync
			atomic.AddInt64(&g.issuesSynced, 1)
		}
	}

	// Update sync state
	newState := &SyncState{
		LastSyncTimestamp: time.Now().Unix(),
		LastSyncISO:       time.Now().UTC().Format(time.RFC3339),
		TotalIssuesSynced: len(issues),
	}

	if lastSync != nil {
		newState.TotalIssuesSynced += lastSync.TotalIssuesSynced
	}

	if err := g.saveLastSync(ctx, stateKey, newState); err != nil {
		atomic.AddInt64(&g.syncErrors, 1)
		g.mu.Lock()
		g.errorCount++
		g.lastError = err.Error()
		g.mu.Unlock()
		return errors.WrapTransient(err, "IssueSync", "pollOnce", "save sync state to KV")
	}

	return nil
}

// emitIssueEvent converts GitHub issue to entity and publishes event.
func (g *IssueSync) emitIssueEvent(issue *githubclient.Issue) error {
	// Convert to IssueEntity
	issueEntity := g.convertToEntity(issue)

	// Marshal to JSON
	data, err := json.Marshal(issueEntity)
	if err != nil {
		atomic.AddInt64(&g.publishErrors, 1)
		return errors.WrapInvalid(err, "IssueSync", "emitIssueEvent", "marshal issue entity")
	}

	// Publish to NATS using natsclient
	conn := g.natsClient.GetConnection()
	if err := conn.Publish(g.config.OutputSubject, data); err != nil {
		atomic.AddInt64(&g.publishErrors, 1)
		g.mu.Lock()
		g.errorCount++
		g.lastError = err.Error()
		g.mu.Unlock()
		return errors.WrapTransient(err, "IssueSync", "emitIssueEvent", "publish to NATS")
	}

	return nil
}

// convertToEntity converts GitHub API response to IssueEntity.
func (g *IssueSync) convertToEntity(issue *githubclient.Issue) *entity.IssueEntity {
	entityID := fmt.Sprintf("org.semmem.github.issues.%d", issue.Number)

	labels := make([]string, len(issue.Labels))
	for i, label := range issue.Labels {
		labels[i] = label.Name
	}

	assignees := make([]string, len(issue.Assignees))
	for i, assignee := range issue.Assignees {
		assignees[i] = assignee.Login
	}

	var closedAt int64
	if issue.ClosedAt != nil {
		closedAt = issue.ClosedAt.Unix()
	}

	return &entity.IssueEntity{
		EntityID:    entityID,
		Type:        string(entity.TypeIssue),
		Number:      issue.Number,
		Title:       issue.Title,
		State:       issue.State,
		Author:      issue.Author.Login,
		Assignees:   assignees,
		Labels:      labels,
		CreatedAt:   issue.CreatedAt.Unix(),
		UpdatedAt:   issue.UpdatedAt.Unix(),
		ClosedAt:    closedAt,
		Body:        issue.Body,
		ExternalURL: issue.URL,
	}
}

// getLastSync retrieves sync state from KV.
func (g *IssueSync) getLastSync(ctx context.Context, key string) (*SyncState, error) {
	entry, err := g.kv.Get(ctx, key)
	if err != nil {
		if err == jetstream.ErrKeyNotFound {
			return nil, nil // First sync
		}
		return nil, err
	}

	var state SyncState
	if err := json.Unmarshal(entry.Value(), &state); err != nil {
		return nil, err
	}

	return &state, nil
}

// saveLastSync saves sync state to KV.
func (g *IssueSync) saveLastSync(ctx context.Context, key string, state *SyncState) error {
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}

	_, err = g.kv.Put(ctx, key, data)
	return err
}

// SyncState tracks the last sync timestamp.
type SyncState struct {
	LastSyncTimestamp int64  `json:"last_sync_timestamp"`
	LastSyncISO       string `json:"last_sync_iso"`
	TotalIssuesSynced int    `json:"total_issues_synced"`
}

// Meta returns component metadata.
func (g *IssueSync) Meta() component.Metadata {
	return component.Metadata{
		Name:        "issue_sync",
		Type:        "input",
		Description: "Syncs GitHub issues via REST API polling",
		Version:     "1.0.0",
	}
}

// InputPorts returns the input ports that this component consumes from.
func (g *IssueSync) InputPorts() []component.Port {
	return []component.Port{} // No input ports - this is a source component
}

// OutputPorts returns the output ports that this component produces to.
func (g *IssueSync) OutputPorts() []component.Port {
	return []component.Port{
		{
			Name:        "issue_events",
			Direction:   component.DirectionOutput,
			Required:    true,
			Description: "GitHub issue sync events",
			Config: component.NATSPort{
				Subject: g.config.OutputSubject,
			},
		},
	}
}

// Health returns the current health status of the component.
func (g *IssueSync) Health() component.HealthStatus {
	g.mu.RLock()
	defer g.mu.RUnlock()

	var uptime time.Duration
	if !g.startTime.IsZero() {
		uptime = time.Since(g.startTime)
	}

	return component.HealthStatus{
		Healthy:    g.healthy,
		LastCheck:  time.Now(),
		ErrorCount: g.errorCount,
		LastError:  g.lastError,
		Uptime:     uptime,
	}
}

// DataFlow returns metrics about message throughput and processing rates.
func (g *IssueSync) DataFlow() component.FlowMetrics {
	g.mu.RLock()
	defer g.mu.RUnlock()

	var messagesPerSecond float64
	if !g.startTime.IsZero() {
		elapsed := time.Since(g.startTime).Seconds()
		if elapsed > 0 {
			messagesPerSecond = float64(atomic.LoadInt64(&g.issuesSynced)) / elapsed
		}
	}

	return component.FlowMetrics{
		MessagesPerSecond: messagesPerSecond,
		BytesPerSecond:    0, // Not tracked
		ErrorRate:         0, // Could calculate from errorCount
		LastActivity:      time.Now(),
	}
}

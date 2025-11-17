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

// PRSyncConfig configures the GitHub PR sync component.
type PRSyncConfig struct {
	Owner               string `json:"owner"`                 // GitHub owner/org
	Repo                string `json:"repo"`                  // GitHub repository
	PollIntervalSeconds int    `json:"poll_interval_seconds"` // Polling interval
	OutputSubject       string `json:"output_subject"`        // NATS subject for events (default: prs.github.updated)
}

// PRSync polls GitHub Pull Requests REST API and emits events.
type PRSync struct {
	config       *PRSyncConfig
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
	prsSynced     int64 // Total PRs synced from GitHub
	syncErrors    int64 // Poll failures
	apiCallErrors int64 // GitHub API call failures
	publishErrors int64 // NATS publish failures
}

// PRSyncState tracks the last sync timestamp.
type PRSyncState struct {
	LastSyncTimestamp int64  `json:"last_sync_timestamp"`
	LastSyncISO       string `json:"last_sync_iso"`
	TotalPRsSynced    int    `json:"total_prs_synced"`
}

// NewPRSync creates a new PRSync component.
func NewPRSync(config *PRSyncConfig, deps ComponentDependencies) *PRSync {
	logger := deps.Logger
	if logger == nil {
		logger = slog.Default()
	}

	// Set defaults
	if config.OutputSubject == "" {
		config.OutputSubject = "prs.github.updated"
	}
	if config.PollIntervalSeconds == 0 {
		config.PollIntervalSeconds = 60 // 1 minute default
	}

	return &PRSync{
		config:       config,
		githubClient: deps.GitHubClient,
		natsClient:   deps.NATSClient,
		logger:       logger,
		stopCh:       make(chan struct{}),
	}
}

// Initialize sets up the component (NATS connection, KV bucket).
func (g *PRSync) Initialize(ctx context.Context) error {
	// Initialize observability
	g.mu.Lock()
	g.state = component.StateInitialized
	g.healthy = true
	g.errorCount = 0
	g.lastError = ""
	g.mu.Unlock()

	// Create KV bucket for sync state using natsclient
	kv, err := g.natsClient.CreateKeyValueBucket(ctx, jetstream.KeyValueConfig{
		Bucket:      "github_pr_sync_state",
		Description: "Tracks GitHub PR sync state",
	})
	if err != nil {
		return errors.WrapTransient(err, "PRSync", "Initialize", "create KV bucket")
	}
	g.kv = kv

	return nil
}

// Start begins polling GitHub Pull Requests REST API.
func (g *PRSync) Start(ctx context.Context) error {
	g.mu.Lock()
	g.state = component.StateStarted
	g.healthy = true
	g.startTime = time.Now()
	g.mu.Unlock()

	ticker := time.NewTicker(time.Duration(g.config.PollIntervalSeconds) * time.Second)
	defer ticker.Stop()

	// Do initial poll immediately
	if err := g.pollOnce(ctx); err != nil {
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
			}
		}
	}
}

// Stop stops the component.
// Context is accepted for interface compatibility but not needed for this simple shutdown.
func (g *PRSync) Stop(ctx context.Context) error {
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

// pollOnce fetches PRs from GitHub and emits events.
func (g *PRSync) pollOnce(ctx context.Context) error {
	// Get last sync state from KV
	stateKey := fmt.Sprintf("%s/%s/last_sync", g.config.Owner, g.config.Repo)
	lastSync, err := g.getLastSync(ctx, stateKey)
	if err != nil {
		atomic.AddInt64(&g.syncErrors, 1)
		g.mu.Lock()
		g.errorCount++
		g.lastError = err.Error()
		g.mu.Unlock()
		return errors.WrapTransient(err, "PRSync", "pollOnce", "get last sync state")
	}

	// Build list options
	opts := githubclient.ListOptions{
		PerPage: 100,
		State:   "all",
	}
	if lastSync != nil && lastSync.LastSyncISO != "" {
		opts.Since = lastSync.LastSyncISO
	}

	// Fetch PRs from GitHub using centralized client
	prs, err := g.githubClient.ListPullRequests(ctx, opts)
	if err != nil {
		atomic.AddInt64(&g.syncErrors, 1)
		g.mu.Lock()
		g.errorCount++
		g.lastError = err.Error()
		g.mu.Unlock()
		return errors.WrapTransient(err, "PRSync", "pollOnce", "fetch PRs from GitHub API")
	}

	// Emit events for each PR
	for _, pr := range prs {
		if err := g.emitPREvent(pr); err != nil {
			g.logger.Warn("Failed to emit event for PR", "pr_number", pr.Number, "error", err)
		} else {
			// Track successful sync
			atomic.AddInt64(&g.prsSynced, 1)
		}
	}

	// Update sync state
	newState := &PRSyncState{
		LastSyncTimestamp: time.Now().Unix(),
		LastSyncISO:       time.Now().UTC().Format(time.RFC3339),
		TotalPRsSynced:    len(prs),
	}

	if lastSync != nil {
		newState.TotalPRsSynced += lastSync.TotalPRsSynced
	}

	if err := g.saveLastSync(ctx, stateKey, newState); err != nil {
		atomic.AddInt64(&g.syncErrors, 1)
		g.mu.Lock()
		g.errorCount++
		g.lastError = err.Error()
		g.mu.Unlock()
		return errors.WrapTransient(err, "PRSync", "pollOnce", "save sync state to KV")
	}

	return nil
}

// emitPREvent converts GitHub PR to entity and publishes event.
func (g *PRSync) emitPREvent(pr *githubclient.PullRequest) error {
	// Convert to PREntity
	prEntity := g.convertToPREntity(pr)

	// Marshal to JSON
	data, err := json.Marshal(prEntity)
	if err != nil {
		atomic.AddInt64(&g.publishErrors, 1)
		return errors.WrapInvalid(err, "PRSync", "emitPREvent", "marshal PR entity")
	}

	// Publish to NATS using natsclient
	conn := g.natsClient.GetConnection()
	if err := conn.Publish(g.config.OutputSubject, data); err != nil {
		atomic.AddInt64(&g.publishErrors, 1)
		g.mu.Lock()
		g.errorCount++
		g.lastError = err.Error()
		g.mu.Unlock()
		return errors.WrapTransient(err, "PRSync", "emitPREvent", "publish to NATS")
	}

	return nil
}

// convertToPREntity converts GitHub PR to PREntity.
func (g *PRSync) convertToPREntity(pr *githubclient.PullRequest) *entity.PREntity {
	entityID := fmt.Sprintf("org.semmem.github.prs.%d", pr.Number)

	prEntity := &entity.PREntity{
		EntityID:     entityID,
		Type:         string(entity.TypePR),
		Number:       pr.Number,
		Title:        pr.Title,
		State:        pr.State,
		IsDraft:      pr.IsDraft,
		Author:       pr.Author.Login,
		CreatedAt:    pr.CreatedAt.Unix(),
		UpdatedAt:    pr.UpdatedAt.Unix(),
		BaseBranch:   pr.BaseBranch,
		HeadBranch:   pr.HeadBranch,
		Additions:    pr.Additions,
		Deletions:    pr.Deletions,
		FilesChanged: pr.FilesChanged,
		Body:         pr.Body,
		ExternalURL:  pr.URL,
	}

	// Handle merged state
	if pr.MergedAt != nil {
		prEntity.MergedAt = pr.MergedAt.Unix()
	}

	if pr.MergedBy != nil {
		prEntity.MergedBy = pr.MergedBy.Login
	}

	// Extract labels
	if len(pr.Labels) > 0 {
		labels := make([]string, 0, len(pr.Labels))
		for _, label := range pr.Labels {
			labels = append(labels, label.Name)
		}
		prEntity.Labels = labels
	}

	// Note: Review counts would require separate API calls
	// The centralized client doesn't include reviews in ListPullRequests
	prEntity.ApprovalCount = 0

	return prEntity
}

// getLastSync retrieves sync state from KV.
func (g *PRSync) getLastSync(ctx context.Context, key string) (*PRSyncState, error) {
	entry, err := g.kv.Get(ctx, key)
	if err != nil {
		if err == jetstream.ErrKeyNotFound {
			return nil, nil // First sync
		}
		return nil, err
	}

	var state PRSyncState
	if err := json.Unmarshal(entry.Value(), &state); err != nil {
		return nil, err
	}

	return &state, nil
}

// saveLastSync saves sync state to KV.
func (g *PRSync) saveLastSync(ctx context.Context, key string, state *PRSyncState) error {
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}

	_, err = g.kv.Put(ctx, key, data)
	return err
}

// Meta returns component metadata.
func (g *PRSync) Meta() component.Metadata {
	return component.Metadata{
		Name:        "pr_sync",
		Type:        "input",
		Description: "Syncs GitHub pull requests via REST API polling",
		Version:     "1.0.0",
	}
}

// InputPorts returns the input ports that this component consumes from.
func (g *PRSync) InputPorts() []component.Port {
	return []component.Port{} // No input ports - this is a source component
}

// OutputPorts returns the output ports that this component produces to.
func (g *PRSync) OutputPorts() []component.Port {
	return []component.Port{
		{
			Name:        "pr_events",
			Direction:   component.DirectionOutput,
			Required:    true,
			Description: "GitHub PR sync events",
			Config: component.NATSPort{
				Subject: g.config.OutputSubject,
			},
		},
	}
}

// Health returns the current health status of the component.
func (g *PRSync) Health() component.HealthStatus {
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
func (g *PRSync) DataFlow() component.FlowMetrics {
	g.mu.RLock()
	defer g.mu.RUnlock()

	var messagesPerSecond float64
	if !g.startTime.IsZero() {
		elapsed := time.Since(g.startTime).Seconds()
		if elapsed > 0 {
			messagesPerSecond = float64(atomic.LoadInt64(&g.prsSynced)) / elapsed
		}
	}

	return component.FlowMetrics{
		MessagesPerSecond: messagesPerSecond,
		BytesPerSecond:    0, // Not tracked
		ErrorRate:         0, // Could calculate from errorCount
		LastActivity:      time.Now(),
	}
}

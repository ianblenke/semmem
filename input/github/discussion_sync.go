package github

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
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

// DiscussionSyncConfig configures the GitHub Discussion sync component.
type DiscussionSyncConfig struct {
	Owner               string `json:"owner"`                 // GitHub owner/org
	Repo                string `json:"repo"`                  // GitHub repository
	PollIntervalSeconds int    `json:"poll_interval_seconds"` // Polling interval
	GitHubAPIURL        string `json:"github_api_url"`        // GitHub API base URL (default: https://api.github.com/graphql)
	GitHubToken         string `json:"github_token"`          // GitHub personal access token
	OutputSubject       string `json:"output_subject"`        // NATS subject for events (default: discussions.github.updated)
}

// DiscussionSync polls GitHub Discussions GraphQL API and emits events.
// TODO: Migrate GraphQL operations to use githubClient when GraphQL support is added to centralized client.
type DiscussionSync struct {
	config       *DiscussionSyncConfig
	githubClient githubclient.Client // Reserved for future GraphQL support
	natsClient   *natsclient.Client
	logger       *slog.Logger
	kv           jetstream.KeyValue
	httpClient   *http.Client // Temporary: until GraphQL is added to centralized client
	stopCh       chan struct{}

	// Observability
	state      component.State
	healthy    bool
	errorCount int
	lastError  string
	startTime  time.Time
	mu         sync.RWMutex // Protects state, healthy, errorCount, lastError, startTime

	// Metrics
	discussionsSynced int64 // Total discussions synced from GitHub
	syncErrors        int64 // Poll failures
	apiCallErrors     int64 // GitHub API call failures
	publishErrors     int64 // NATS publish failures
}

// GraphQL query for fetching discussions
const discussionsQuery = `
query GetDiscussions($owner: String!, $repo: String!, $cursor: String) {
  repository(owner: $owner, name: $repo) {
    discussions(first: 20, after: $cursor, orderBy: {field: UPDATED_AT, direction: DESC}) {
      pageInfo {
        hasNextPage
        endCursor
      }
      nodes {
        id
        number
        title
        body
        category {
          name
          slug
        }
        author {
          login
        }
        isAnswered
        answer {
          id
          createdAt
          isAnswer
        }
        createdAt
        updatedAt
        url
        comments(first: 100) {
          nodes {
            id
            body
            author {
              login
            }
            createdAt
            isAnswer
            url
          }
        }
      }
    }
  }
}
`

// GraphQLDiscussionsResponse contains the response from the GitHub Discussions GraphQL query.
type GraphQLDiscussionsResponse struct {
	Data struct {
		Repository struct {
			Discussions struct {
				PageInfo struct {
					HasNextPage bool   `json:"hasNextPage"`
					EndCursor   string `json:"endCursor"`
				} `json:"pageInfo"`
				Nodes []GraphQLDiscussion `json:"nodes"`
			} `json:"discussions"`
		} `json:"repository"`
	} `json:"data"`
}

// GraphQLDiscussion represents a GitHub discussion from the GraphQL API.
type GraphQLDiscussion struct {
	ID     string `json:"id"`
	Number int    `json:"number"`
	Title  string `json:"title"`
	Body   string `json:"body"`
	Category struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	} `json:"category"`
	Author struct {
		Login string `json:"login"`
	} `json:"author"`
	IsAnswered bool `json:"isAnswered"`
	Answer     *struct {
		ID        string `json:"id"`
		CreatedAt string `json:"createdAt"`
		IsAnswer  bool   `json:"isAnswer"`
	} `json:"answer"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
	URL       string `json:"url"`
	Comments  struct {
		Nodes []GraphQLDiscussionComment `json:"nodes"`
	} `json:"comments"`
}

// GraphQLDiscussionComment represents a comment on a GitHub discussion from the GraphQL API.
type GraphQLDiscussionComment struct {
	ID   string `json:"id"`
	Body string `json:"body"`
	Author struct {
		Login string `json:"login"`
	} `json:"author"`
	CreatedAt string `json:"createdAt"`
	IsAnswer  bool   `json:"isAnswer"`
	URL       string `json:"url"`
}

// DiscussionSyncState tracks the last sync timestamp and cursor.
type DiscussionSyncState struct {
	LastSyncTimestamp      int64  `json:"last_sync_timestamp"`
	LastSyncISO            string `json:"last_sync_iso"`
	TotalDiscussionsSynced int    `json:"total_discussions_synced"`
	LastCursor             string `json:"last_cursor,omitempty"`
}

// NewDiscussionSync creates a new DiscussionSync component.
func NewDiscussionSync(config *DiscussionSyncConfig, deps ComponentDependencies) *DiscussionSync {
	logger := deps.Logger
	if logger == nil {
		logger = slog.Default()
	}

	// Set defaults
	if config.GitHubAPIURL == "" {
		config.GitHubAPIURL = "https://api.github.com/graphql"
	}
	if config.OutputSubject == "" {
		config.OutputSubject = "discussions.github.updated"
	}
	if config.PollIntervalSeconds == 0 {
		config.PollIntervalSeconds = 300 // 5 minutes default
	}

	return &DiscussionSync{
		config:       config,
		githubClient: deps.GitHubClient, // Stored but not used yet - waiting for GraphQL support
		natsClient:   deps.NATSClient,
		logger:       logger,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		stopCh: make(chan struct{}),
	}
}

// Initialize sets up the component (NATS connection, KV bucket).
func (g *DiscussionSync) Initialize(ctx context.Context) error {
	// Initialize observability
	g.mu.Lock()
	g.state = component.StateInitialized
	g.healthy = true
	g.errorCount = 0
	g.lastError = ""
	g.mu.Unlock()

	// Create KV bucket for sync state using natsclient
	kv, err := g.natsClient.CreateKeyValueBucket(ctx, jetstream.KeyValueConfig{
		Bucket:      "github_discussion_sync_state",
		Description: "Tracks GitHub Discussion sync state",
	})
	if err != nil {
		return errors.WrapTransient(err, "DiscussionSync", "Initialize", "create KV bucket")
	}
	g.kv = kv

	return nil
}

// Start begins polling GitHub Discussions GraphQL API.
func (g *DiscussionSync) Start(ctx context.Context) error {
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
func (g *DiscussionSync) Stop(ctx context.Context) error {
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

// pollOnce fetches discussions from GitHub and emits events.
func (g *DiscussionSync) pollOnce(ctx context.Context) error {
	// Get last sync state from KV
	stateKey := fmt.Sprintf("%s/%s/last_sync", g.config.Owner, g.config.Repo)
	lastSync, err := g.getLastSync(ctx, stateKey)
	if err != nil {
		atomic.AddInt64(&g.syncErrors, 1)
		g.mu.Lock()
		g.errorCount++
		g.lastError = err.Error()
		g.mu.Unlock()
		return errors.WrapTransient(err, "DiscussionSync", "pollOnce", "get last sync state")
	}

	var cursor string
	if lastSync != nil {
		cursor = lastSync.LastCursor
	}

	// Fetch discussions from GitHub GraphQL
	discussions, hasNextPage, endCursor, err := g.fetchDiscussions(ctx, cursor)
	if err != nil {
		atomic.AddInt64(&g.syncErrors, 1)
		g.mu.Lock()
		g.errorCount++
		g.lastError = err.Error()
		g.mu.Unlock()
		return errors.WrapTransient(err, "DiscussionSync", "pollOnce", "fetch discussions from GitHub API")
	}

	// Emit events for each discussion
	for _, discussion := range discussions {
		if err := g.emitDiscussionEvent(discussion); err != nil {
			g.logger.Warn("Failed to emit event for discussion", "discussion_number", discussion.Number, "error", err)
		} else {
			// Track successful sync
			atomic.AddInt64(&g.discussionsSynced, 1)
		}
	}

	// Update sync state
	newState := &DiscussionSyncState{
		LastSyncTimestamp:      time.Now().Unix(),
		LastSyncISO:            time.Now().UTC().Format(time.RFC3339),
		TotalDiscussionsSynced: len(discussions),
		LastCursor:             endCursor,
	}

	if lastSync != nil {
		newState.TotalDiscussionsSynced += lastSync.TotalDiscussionsSynced
	}

	if err := g.saveLastSync(ctx, stateKey, newState); err != nil {
		atomic.AddInt64(&g.syncErrors, 1)
		g.mu.Lock()
		g.errorCount++
		g.lastError = err.Error()
		g.mu.Unlock()
		return errors.WrapTransient(err, "DiscussionSync", "pollOnce", "save sync state to KV")
	}

	// If there's more data, could optionally continue pagination here
	_ = hasNextPage

	return nil
}

// fetchDiscussions makes GraphQL request to GitHub API.
func (g *DiscussionSync) fetchDiscussions(ctx context.Context, cursor string) ([]GraphQLDiscussion, bool, string, error) {
	// Build GraphQL request
	variables := map[string]interface{}{
		"owner": g.config.Owner,
		"repo":  g.config.Repo,
	}
	if cursor != "" {
		variables["cursor"] = cursor
	}

	requestBody := map[string]interface{}{
		"query":     discussionsQuery,
		"variables": variables,
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		atomic.AddInt64(&g.apiCallErrors, 1)
		return nil, false, "", errors.WrapInvalid(err, "DiscussionSync", "fetchDiscussions", "marshal GraphQL request")
	}

	req, err := http.NewRequestWithContext(ctx, "POST", g.config.GitHubAPIURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		atomic.AddInt64(&g.apiCallErrors, 1)
		return nil, false, "", errors.WrapTransient(err, "DiscussionSync", "fetchDiscussions", "create HTTP request")
	}

	// Set GitHub authentication header
	if g.config.GitHubToken != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", g.config.GitHubToken))
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.httpClient.Do(req)
	if err != nil {
		atomic.AddInt64(&g.apiCallErrors, 1)
		return nil, false, "", errors.WrapTransient(err, "DiscussionSync", "fetchDiscussions", "execute HTTP request")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		atomic.AddInt64(&g.apiCallErrors, 1)
		body, _ := io.ReadAll(resp.Body)
		return nil, false, "", errors.WrapTransient(
			fmt.Errorf("status %d: %s", resp.StatusCode, string(body)),
			"DiscussionSync", "fetchDiscussions", "GitHub API error")
	}

	var response GraphQLDiscussionsResponse
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		atomic.AddInt64(&g.apiCallErrors, 1)
		return nil, false, "", errors.WrapInvalid(err, "DiscussionSync", "fetchDiscussions", "decode GitHub API response")
	}

	discussions := response.Data.Repository.Discussions.Nodes
	pageInfo := response.Data.Repository.Discussions.PageInfo

	return discussions, pageInfo.HasNextPage, pageInfo.EndCursor, nil
}

// emitDiscussionEvent converts GraphQL discussion to entity and publishes event.
func (g *DiscussionSync) emitDiscussionEvent(discussion GraphQLDiscussion) error {
	// Convert to DiscussionEntity
	discussionEntity := g.convertToDiscussionEntity(&discussion)

	// Marshal to JSON
	data, err := json.Marshal(discussionEntity)
	if err != nil {
		atomic.AddInt64(&g.publishErrors, 1)
		return errors.WrapInvalid(err, "DiscussionSync", "emitDiscussionEvent", "marshal discussion entity")
	}

	// Publish to NATS using natsclient
	conn := g.natsClient.GetConnection()
	if err := conn.Publish(g.config.OutputSubject, data); err != nil {
		atomic.AddInt64(&g.publishErrors, 1)
		g.mu.Lock()
		g.errorCount++
		g.lastError = err.Error()
		g.mu.Unlock()
		return errors.WrapTransient(err, "DiscussionSync", "emitDiscussionEvent", "publish to NATS")
	}

	return nil
}

// convertToDiscussionEntity converts GraphQL response to DiscussionEntity.
func (g *DiscussionSync) convertToDiscussionEntity(discussion *GraphQLDiscussion) *entity.DiscussionEntity {
	entityID := fmt.Sprintf("org.semmem.github.discussions.%d", discussion.Number)

	createdAt, _ := time.Parse(time.RFC3339, discussion.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, discussion.UpdatedAt)

	return &entity.DiscussionEntity{
		EntityID:    entityID,
		Type:        string(entity.TypeDiscussion),
		Number:      discussion.Number,
		Title:       discussion.Title,
		Category:    discussion.Category.Name,
		Author:      discussion.Author.Login,
		Answered:    discussion.IsAnswered,
		CreatedAt:   createdAt.Unix(),
		UpdatedAt:   updatedAt.Unix(),
		Body:        discussion.Body,
		ExternalURL: discussion.URL,
	}
}

// getLastSync retrieves sync state from KV.
func (g *DiscussionSync) getLastSync(ctx context.Context, key string) (*DiscussionSyncState, error) {
	entry, err := g.kv.Get(ctx, key)
	if err != nil {
		if err == jetstream.ErrKeyNotFound {
			return nil, nil // First sync
		}
		return nil, err
	}

	var state DiscussionSyncState
	if err := json.Unmarshal(entry.Value(), &state); err != nil {
		return nil, err
	}

	return &state, nil
}

// saveLastSync saves sync state to KV.
func (g *DiscussionSync) saveLastSync(ctx context.Context, key string, state *DiscussionSyncState) error {
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}

	_, err = g.kv.Put(ctx, key, data)
	return err
}

// Meta returns component metadata.
func (g *DiscussionSync) Meta() component.Metadata {
	return component.Metadata{
		Name:        "discussion_sync",
		Type:        "input",
		Description: "Syncs GitHub discussions via GraphQL API polling",
		Version:     "1.0.0",
	}
}

// InputPorts returns the input ports that this component consumes from.
func (g *DiscussionSync) InputPorts() []component.Port {
	return []component.Port{} // No input ports - this is a source component
}

// OutputPorts returns the output ports that this component produces to.
func (g *DiscussionSync) OutputPorts() []component.Port {
	return []component.Port{
		{
			Name:        "discussion_events",
			Direction:   component.DirectionOutput,
			Required:    true,
			Description: "GitHub discussion sync events",
			Config: component.NATSPort{
				Subject: g.config.OutputSubject,
			},
		},
	}
}

// Health returns the current health status of the component.
func (g *DiscussionSync) Health() component.HealthStatus {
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
func (g *DiscussionSync) DataFlow() component.FlowMetrics {
	g.mu.RLock()
	defer g.mu.RUnlock()

	var messagesPerSecond float64
	if !g.startTime.IsZero() {
		elapsed := time.Since(g.startTime).Seconds()
		if elapsed > 0 {
			messagesPerSecond = float64(atomic.LoadInt64(&g.discussionsSynced)) / elapsed
		}
	}

	return component.FlowMetrics{
		MessagesPerSecond: messagesPerSecond,
		BytesPerSecond:    0, // Not tracked
		ErrorRate:         0, // Could calculate from errorCount
		LastActivity:      time.Now(),
	}
}

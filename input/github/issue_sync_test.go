package github

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/c360/semmem/entity"
	githubclient "github.com/c360/semmem/github"
	"github.com/c360/semmem/test"
	"github.com/c360/semstreams/natsclient"
	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupTest is a helper that creates NATS client for tests
func setupTest(t *testing.T) *natsclient.Client {
	t.Helper()
	tc := test.GetSharedNATSClient(t)
	return tc.Client
}

func TestGitHubIssueSync_Initialize(t *testing.T) {
	// Create mock GitHub client
	mockClient := githubclient.NewMockClient()

	// Create component config
	config := &IssueSyncConfig{
		Owner:               "c360",
		Repo:                "semstreams",
		PollIntervalSeconds: 60,
	}

	// Create component
	natsClient := setupTest(t)

	sync := NewIssueSync(config, ComponentDependencies{GitHubClient: mockClient, NATSClient: natsClient})
	require.NotNil(t, sync)

	// Initialize should create KV bucket for state tracking
	ctx := context.Background()
	err := sync.Initialize(ctx)
	require.NoError(t, err)

	// Verify KV bucket was created
	js, err := natsClient.JetStream()
	require.NoError(t, err)
	kv, err := js.KeyValue(ctx, "github_issue_sync_state")
	require.NoError(t, err)
	require.NotNil(t, kv)
}

func TestGitHubIssueSync_PollIssues(t *testing.T) {
	// Create mock GitHub client
	mockClient := githubclient.NewMockClient()

	// Configure mock to return test issues
	testIssues := []*githubclient.Issue{
		{
			Number:    42,
			Title:     "Test Issue",
			State:     "open",
			Author:    githubclient.User{Login: "testuser"},
			CreatedAt: time.Now().Add(-24 * time.Hour),
			UpdatedAt: time.Now(),
			Body:      "Test issue body",
			URL:       "https://github.com/c360/semstreams/issues/42",
		},
	}
	mockClient.OnListIssues(func(opts githubclient.ListOptions) ([]*githubclient.Issue, error) {
		return testIssues, nil
	})

	// Create component
	config := &IssueSyncConfig{
		Owner:               "c360",
		Repo:                "semstreams",
		PollIntervalSeconds: 60,
	}

	natsClient := setupTest(t)

	sync := NewIssueSync(config, ComponentDependencies{GitHubClient: mockClient, NATSClient: natsClient})
	ctx := context.Background()
	err := sync.Initialize(ctx)
	require.NoError(t, err)

	// Perform one poll
	err = sync.pollOnce(ctx)
	require.NoError(t, err)

	// Verify mock was called
	assert.Equal(t, 1, mockClient.GetListIssuesCallCount())
}

func TestGitHubIssueSync_EmitEvents(t *testing.T) {
	// Create mock GitHub client
	mockClient := githubclient.NewMockClient()

	// Configure mock to return test issues
	testIssues := []*githubclient.Issue{
		{
			Number:    123,
			Title:     "Feature Request",
			State:     "open",
			Author:    githubclient.User{Login: "contributor"},
			CreatedAt: time.Now().Add(-48 * time.Hour),
			UpdatedAt: time.Now(),
			Body:      "Please add this feature",
			URL:       "https://github.com/c360/semstreams/issues/123",
			Labels: []githubclient.Label{
				{Name: "enhancement"},
				{Name: "good first issue"},
			},
		},
	}
	mockClient.OnListIssues(func(opts githubclient.ListOptions) ([]*githubclient.Issue, error) {
		return testIssues, nil
	})

	// Create component
	config := &IssueSyncConfig{
		Owner:               "c360",
		Repo:                "semstreams",
		PollIntervalSeconds: 60,
		OutputSubject:       "issues.github.updated",
	}

	natsClient := setupTest(t)

	sync := NewIssueSync(config, ComponentDependencies{GitHubClient: mockClient, NATSClient: natsClient})
	ctx := context.Background()
	err := sync.Initialize(ctx)
	require.NoError(t, err)

	// Subscribe to output subject
	eventCh := make(chan *nats.Msg, 10)
	nc := natsClient.GetConnection()
	sub, err := nc.Subscribe(config.OutputSubject, func(msg *nats.Msg) {
		eventCh <- msg
	})
	require.NoError(t, err)
	defer sub.Unsubscribe()

	// Poll once to emit events
	err = sync.pollOnce(ctx)
	require.NoError(t, err)

	// Wait for events
	timeout := time.After(2 * time.Second)
	var receivedEvent *nats.Msg
	select {
	case receivedEvent = <-eventCh:
		// Got event
	case <-timeout:
		t.Fatal("Timeout waiting for issue event")
	}

	// Verify event structure
	require.NotNil(t, receivedEvent)

	var issueEntity entity.IssueEntity
	err = json.Unmarshal(receivedEvent.Data, &issueEntity)
	require.NoError(t, err)

	assert.NotEmpty(t, issueEntity.EntityID)
	assert.Equal(t, string(entity.TypeIssue), issueEntity.Type)
	assert.Equal(t, 123, issueEntity.Number)
	assert.Equal(t, "Feature Request", issueEntity.Title)
	assert.Contains(t, issueEntity.Labels, "enhancement")
}

func TestGitHubIssueSync_IncrementalSync(t *testing.T) {
	// Create mock GitHub client
	mockClient := githubclient.NewMockClient()

	// Track calls to verify incremental sync
	callCount := 0
	mockClient.OnListIssues(func(opts githubclient.ListOptions) ([]*githubclient.Issue, error) {
		callCount++
		// First call returns issues
		if callCount == 1 {
			return []*githubclient.Issue{
				{
					Number:    100,
					Title:     "Initial Issue",
					State:     "open",
					Author:    githubclient.User{Login: "user1"},
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
					URL:       "https://github.com/c360/semstreams/issues/100",
				},
			}, nil
		}
		// Second call with 'since' parameter
		if opts.Since != "" {
			return []*githubclient.Issue{
				{
					Number:    101,
					Title:     "New Issue",
					State:     "open",
					Author:    githubclient.User{Login: "user2"},
					CreatedAt: time.Now(),
					UpdatedAt: time.Now(),
					URL:       "https://github.com/c360/semstreams/issues/101",
				},
			}, nil
		}
		return []*githubclient.Issue{}, nil
	})

	// Create component
	config := &IssueSyncConfig{
		Owner:               "c360",
		Repo:                "semstreams",
		PollIntervalSeconds: 60,
	}

	natsClient := setupTest(t)

	sync := NewIssueSync(config, ComponentDependencies{GitHubClient: mockClient, NATSClient: natsClient})
	ctx := context.Background()
	err := sync.Initialize(ctx)
	require.NoError(t, err)

	// First poll
	err = sync.pollOnce(ctx)
	require.NoError(t, err)

	// Second poll (should use 'since' parameter)
	err = sync.pollOnce(ctx)
	require.NoError(t, err)

	// Verify incremental calls
	assert.Equal(t, 2, mockClient.GetListIssuesCallCount())
}

func TestGitHubIssueSync_RateLimitHandling(t *testing.T) {
	// Create mock GitHub client
	mockClient := githubclient.NewMockClient()

	// Configure mock to simulate rate limit
	mockClient.OnListIssues(func(opts githubclient.ListOptions) ([]*githubclient.Issue, error) {
		return nil, fmt.Errorf("rate limit exceeded")
	})

	// Create component
	config := &IssueSyncConfig{
		Owner:               "c360",
		Repo:                "semstreams",
		PollIntervalSeconds: 60,
	}

	natsClient := setupTest(t)

	sync := NewIssueSync(config, ComponentDependencies{GitHubClient: mockClient, NATSClient: natsClient})
	ctx := context.Background()
	err := sync.Initialize(ctx)
	require.NoError(t, err)

	// Poll should return error
	err = sync.pollOnce(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "rate limit")
}

func TestGitHubIssueSync_StateTracking(t *testing.T) {
	// Create mock GitHub client
	mockClient := githubclient.NewMockClient()

	// Configure mock to return test issues
	testIssues := []*githubclient.Issue{
		{
			Number:    200,
			Title:     "State test",
			State:     "open",
			Author:    githubclient.User{Login: "tester"},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			URL:       "https://github.com/c360/semstreams/issues/200",
		},
	}
	mockClient.OnListIssues(func(opts githubclient.ListOptions) ([]*githubclient.Issue, error) {
		return testIssues, nil
	})

	// Create component
	config := &IssueSyncConfig{
		Owner:               "c360",
		Repo:                "semstreams",
		PollIntervalSeconds: 60,
	}

	natsClient := setupTest(t)

	sync := NewIssueSync(config, ComponentDependencies{GitHubClient: mockClient, NATSClient: natsClient})
	ctx := context.Background()
	err := sync.Initialize(ctx)
	require.NoError(t, err)

	// Perform sync
	err = sync.pollOnce(ctx)
	require.NoError(t, err)

	// Verify state was saved in KV
	js, err := natsClient.JetStream()
	require.NoError(t, err)
	kv, err := js.KeyValue(ctx, "github_issue_sync_state")
	require.NoError(t, err)

	stateKey := "c360/semstreams/last_sync"
	entry, err := kv.Get(ctx, stateKey)
	require.NoError(t, err)

	// Should have timestamp
	var state SyncState
	err = json.Unmarshal(entry.Value(), &state)
	require.NoError(t, err)

	assert.NotZero(t, state.LastSyncTimestamp)
	assert.NotEmpty(t, state.LastSyncISO)
	assert.Equal(t, 1, state.TotalIssuesSynced)
}

func TestGitHubIssueSync_ConvertToEntity(t *testing.T) {
	sync := &IssueSync{
		config: &IssueSyncConfig{
			Owner: "c360",
			Repo:  "semstreams",
		},
	}

	// Create test issue using centralized type
	now := time.Now()
	closedAt := now.Add(-1 * time.Hour)
	issue := &githubclient.Issue{
		Number:    42,
		Title:     "Test Issue",
		State:     "closed",
		Author:    githubclient.User{Login: "contributor1"},
		Body:      "This is a test issue",
		URL:       "https://github.com/c360/semstreams/issues/42",
		CreatedAt: now.Add(-48 * time.Hour),
		UpdatedAt: now,
		ClosedAt:  &closedAt,
		Labels: []githubclient.Label{
			{Name: "bug"},
			{Name: "urgent"},
		},
		Assignees: []githubclient.User{
			{Login: "assignee1"},
			{Login: "assignee2"},
		},
	}

	// Convert to entity
	issueEntity := sync.convertToEntity(issue)

	// Verify issue properties
	assert.Equal(t, 42, issueEntity.Number)
	assert.Equal(t, "Test Issue", issueEntity.Title)
	assert.Equal(t, "closed", issueEntity.State)
	assert.Equal(t, "contributor1", issueEntity.Author)
	assert.NotZero(t, issueEntity.ClosedAt)

	// Verify labels
	assert.Contains(t, issueEntity.Labels, "bug")
	assert.Contains(t, issueEntity.Labels, "urgent")

	// Verify assignees
	assert.Contains(t, issueEntity.Assignees, "assignee1")
	assert.Contains(t, issueEntity.Assignees, "assignee2")

	// Verify body is included
	assert.NotEmpty(t, issueEntity.Body)
	assert.Contains(t, issueEntity.Body, "test issue")
}

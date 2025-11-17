package github

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/c360/semmem/entity"
	githubclient "github.com/c360/semmem/github"
	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGitHubPRSync_Initialize(t *testing.T) {
	// Create mock GitHub client
	mockClient := githubclient.NewMockClient()

	// Create component config
	config := &PRSyncConfig{
		Owner:               "c360",
		Repo:                "semstreams",
		PollIntervalSeconds: 60,
	}

	// Get test NATS client
	natsClient := setupTest(t)

	// Create component with mock client
	sync := NewPRSync(config, ComponentDependencies{
		GitHubClient: mockClient,
		NATSClient:   natsClient,
	})
	require.NotNil(t, sync)

	// Initialize should create KV bucket for state tracking
	ctx := context.Background()
	err := sync.Initialize(ctx)
	require.NoError(t, err)

	// Verify KV bucket was created
	js, err := natsClient.JetStream()
	require.NoError(t, err)
	kv, err := js.KeyValue(ctx, "github_pr_sync_state")
	require.NoError(t, err)
	require.NotNil(t, kv)
}

func TestGitHubPRSync_PollPRs(t *testing.T) {
	// Create mock GitHub client
	mockClient := githubclient.NewMockClient()

	// Configure mock to return test PRs
	testPRs := []*githubclient.PullRequest{
		{
			Number:       123,
			Title:        "Test PR",
			State:        "open",
			IsDraft:      false,
			Author:       githubclient.User{Login: "testuser"},
			CreatedAt:    time.Now().Add(-24 * time.Hour),
			UpdatedAt:    time.Now(),
			BaseBranch:   "main",
			HeadBranch:   "feature",
			URL:          "https://github.com/c360/semstreams/pull/123",
			Additions:    100,
			Deletions:    50,
			FilesChanged: 5,
		},
	}
	mockClient.OnListPullRequests(func(opts githubclient.ListOptions) ([]*githubclient.PullRequest, error) {
		return testPRs, nil
	})

	// Create component
	config := &PRSyncConfig{
		Owner:               "c360",
		Repo:                "semstreams",
		PollIntervalSeconds: 60,
	}

	natsClient := setupTest(t)
	sync := NewPRSync(config, ComponentDependencies{
		GitHubClient: mockClient,
		NATSClient:   natsClient,
	})
	ctx := context.Background()
	err := sync.Initialize(ctx)
	require.NoError(t, err)

	// Perform one poll
	err = sync.pollOnce(ctx)
	require.NoError(t, err)

	// Verify mock was called
	assert.Equal(t, 1, mockClient.ListPullRequestsCallCount())
}

func TestGitHubPRSync_EmitEvents(t *testing.T) {
	// Create mock GitHub client
	mockClient := githubclient.NewMockClient()

	// Configure mock to return test PRs
	testPRs := []*githubclient.PullRequest{
		{
			Number:       456,
			Title:        "Feature PR",
			State:        "open",
			IsDraft:      false,
			Author:       githubclient.User{Login: "contributor"},
			CreatedAt:    time.Now().Add(-48 * time.Hour),
			UpdatedAt:    time.Now(),
			BaseBranch:   "main",
			HeadBranch:   "feature/new",
			URL:          "https://github.com/c360/semstreams/pull/456",
			Additions:    200,
			Deletions:    10,
			FilesChanged: 8,
		},
	}
	mockClient.OnListPullRequests(func(opts githubclient.ListOptions) ([]*githubclient.PullRequest, error) {
		return testPRs, nil
	})

	// Create component
	config := &PRSyncConfig{
		Owner:               "c360",
		Repo:                "semstreams",
		PollIntervalSeconds: 60,
		OutputSubject:       "prs.github.updated",
	}

	natsClient := setupTest(t)
	sync := NewPRSync(config, ComponentDependencies{
		GitHubClient: mockClient,
		NATSClient:   natsClient,
	})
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
		t.Fatal("Timeout waiting for PR event")
	}

	// Verify event structure
	require.NotNil(t, receivedEvent)

	var prEntity entity.PREntity
	err = json.Unmarshal(receivedEvent.Data, &prEntity)
	require.NoError(t, err)

	assert.NotEmpty(t, prEntity.EntityID)
	assert.Equal(t, string(entity.TypePR), prEntity.Type)
	assert.Equal(t, 456, prEntity.Number)
	assert.Equal(t, "Feature PR", prEntity.Title)
}

func TestGitHubPRSync_StateTracking(t *testing.T) {
	// Create mock GitHub client
	mockClient := githubclient.NewMockClient()

	// Configure mock to return test PRs
	testPRs := []*githubclient.PullRequest{
		{
			Number:       789,
			Title:        "State tracking test",
			State:        "open",
			Author:       githubclient.User{Login: "tester"},
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
			BaseBranch:   "main",
			HeadBranch:   "test",
			URL:          "https://github.com/c360/semstreams/pull/789",
			FilesChanged: 3,
		},
	}
	mockClient.OnListPullRequests(func(opts githubclient.ListOptions) ([]*githubclient.PullRequest, error) {
		return testPRs, nil
	})

	// Create component
	config := &PRSyncConfig{
		Owner:               "c360",
		Repo:                "semstreams",
		PollIntervalSeconds: 60,
	}

	natsClient := setupTest(t)
	sync := NewPRSync(config, ComponentDependencies{
		GitHubClient: mockClient,
		NATSClient:   natsClient,
	})
	ctx := context.Background()
	err := sync.Initialize(ctx)
	require.NoError(t, err)

	// Perform sync
	err = sync.pollOnce(ctx)
	require.NoError(t, err)

	// Verify state was saved in KV
	js, err := natsClient.JetStream()
	require.NoError(t, err)
	kv, err := js.KeyValue(ctx, "github_pr_sync_state")
	require.NoError(t, err)

	stateKey := "c360/semstreams/last_sync"
	entry, err := kv.Get(ctx, stateKey)
	require.NoError(t, err)

	// Should have timestamp
	var state PRSyncState
	err = json.Unmarshal(entry.Value(), &state)
	require.NoError(t, err)

	assert.NotZero(t, state.LastSyncTimestamp)
	assert.NotEmpty(t, state.LastSyncISO)
	assert.Equal(t, 1, state.TotalPRsSynced)
}

func TestGitHubPRSync_ConvertToPREntity(t *testing.T) {
	sync := &PRSync{
		config: &PRSyncConfig{
			Owner: "c360",
			Repo:  "semstreams",
		},
	}

	// Create test PR using centralized type
	now := time.Now()
	mergedAt := now.Add(-1 * time.Hour)
	pr := &githubclient.PullRequest{
		Number:       123,
		Title:        "Implement JWT authentication",
		State:        "merged",
		IsDraft:      false,
		Author:       githubclient.User{Login: "contributor1"},
		BaseBranch:   "main",
		HeadBranch:   "feature/jwt-auth",
		Additions:    342,
		Deletions:    28,
		FilesChanged: 15,
		Body:         "Implementation details in docs/specs/auth.md",
		URL:          "https://github.com/c360/semstreams/pull/123",
		CreatedAt:    now.Add(-48 * time.Hour),
		UpdatedAt:    now,
		MergedAt:     &mergedAt,
		MergedBy:     &githubclient.User{Login: "maintainer1"},
		Labels: []githubclient.Label{
			{Name: "feature"},
			{Name: "security"},
		},
	}

	// Convert to entity
	prEntity := sync.convertToPREntity(pr)

	// Verify PR properties
	assert.Equal(t, 123, prEntity.Number)
	assert.Equal(t, "Implement JWT authentication", prEntity.Title)
	assert.Equal(t, "merged", prEntity.State)
	assert.False(t, prEntity.IsDraft)
	assert.Equal(t, "contributor1", prEntity.Author)
	assert.Equal(t, "main", prEntity.BaseBranch)
	assert.Equal(t, "feature/jwt-auth", prEntity.HeadBranch)
	assert.NotZero(t, prEntity.MergedAt)
	assert.Equal(t, "maintainer1", prEntity.MergedBy)
	assert.Equal(t, 342, prEntity.Additions)
	assert.Equal(t, 28, prEntity.Deletions)
	assert.Equal(t, 15, prEntity.FilesChanged)

	// Verify labels
	assert.Contains(t, prEntity.Labels, "feature")
	assert.Contains(t, prEntity.Labels, "security")

	// Note: ApprovalCount is 0 because centralized client doesn't include reviews in list operation
	assert.Equal(t, 0, prEntity.ApprovalCount)

	// Verify body is included
	assert.NotEmpty(t, prEntity.Body)
	assert.Contains(t, prEntity.Body, "docs/specs/auth.md")
}

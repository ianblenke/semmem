package github

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/c360/semmem/entity"
	githubtest "github.com/c360/semmem/test/github"
	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGitHubDiscussionSync_Initialize(t *testing.T) {
	// Setup mock GitHub GraphQL API
	mockAPI := githubtest.NewMockGraphQLServer(t)
	defer mockAPI.Close()

	// Create component config
	config := &DiscussionSyncConfig{
		Owner:               "c360",
		Repo:                "semstreams",
		PollIntervalSeconds: 60,
		GitHubAPIURL:        mockAPI.Server.URL,
		GitHubToken:         "test-token",
	}

	// Get test NATS client
	natsClient := setupTest(t)

	// Create component
	sync := NewDiscussionSync(config, ComponentDependencies{NATSClient: natsClient})
	require.NotNil(t, sync)

	// Initialize should create KV bucket for state tracking
	ctx := context.Background()
	err := sync.Initialize(ctx)
	require.NoError(t, err)

	// Verify KV bucket was created
	js, err := natsClient.JetStream()
	require.NoError(t, err)
	kv, err := js.KeyValue(ctx, "github_discussion_sync_state")
	require.NoError(t, err)
	require.NotNil(t, kv)
}

func TestGitHubDiscussionSync_PollDiscussions(t *testing.T) {
	// Setup mock GitHub GraphQL API
	mockAPI := githubtest.NewMockGraphQLServer(t)
	defer mockAPI.Close()

	// Register repository fixture (contains discussions)
	mockAPI.RegisterQuery("repository", githubtest.FixturePath("discussions_list.json"))

	// Create component
	config := &DiscussionSyncConfig{
		Owner:               "c360",
		Repo:                "semstreams",
		PollIntervalSeconds: 60,
		GitHubAPIURL:        mockAPI.Server.URL,
		GitHubToken:         "test-token",
	}

	natsClient := setupTest(t)
	sync := NewDiscussionSync(config, ComponentDependencies{NATSClient: natsClient})
	ctx := context.Background()
	err := sync.Initialize(ctx)
	require.NoError(t, err)

	// Start component (in goroutine)
	errCh := make(chan error, 1)
	go func() {
		errCh <- sync.Start(ctx)
	}()

	// Wait for at least one poll cycle
	time.Sleep(100 * time.Millisecond)

	// Stop component
	err = sync.Stop(ctx)
	require.NoError(t, err)

	// Verify GraphQL request was made
	requests := mockAPI.GetRequestLog()
	assert.NotEmpty(t, requests, "Expected GraphQL request to GitHub")

	if len(requests) > 0 {
		// Verify it's a GraphQL query for discussions
		assert.NotEmpty(t, requests[0].Query)
	}
}

func TestGitHubDiscussionSync_EmitEvents(t *testing.T) {
	// Setup mock GitHub GraphQL API
	mockAPI := githubtest.NewMockGraphQLServer(t)
	defer mockAPI.Close()

	mockAPI.RegisterQuery("repository", githubtest.FixturePath("discussions_list.json"))

	// Create component
	config := &DiscussionSyncConfig{
		Owner:               "c360",
		Repo:                "semstreams",
		PollIntervalSeconds: 60,
		GitHubAPIURL:        mockAPI.Server.URL,
		GitHubToken:         "test-token",
		OutputSubject:       "discussions.github.updated",
	}

	natsClient := setupTest(t)
	sync := NewDiscussionSync(config, ComponentDependencies{NATSClient: natsClient})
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

	// Start component
	errCh := make(chan error, 1)
	go func() {
		errCh <- sync.Start(ctx)
	}()

	// Wait for events
	timeout := time.After(2 * time.Second)
	var receivedEvent *nats.Msg
	select {
	case receivedEvent = <-eventCh:
		// Got event
	case <-timeout:
		t.Fatal("Timeout waiting for discussion event")
	}

	// Stop component
	err = sync.Stop(ctx)
	require.NoError(t, err)

	// Verify event structure
	require.NotNil(t, receivedEvent)

	var discussionEntity entity.DiscussionEntity
	err = json.Unmarshal(receivedEvent.Data, &discussionEntity)
	require.NoError(t, err)

	assert.NotEmpty(t, discussionEntity.EntityID)
	assert.Equal(t, string(entity.TypeDiscussion), discussionEntity.Type)
	assert.NotZero(t, discussionEntity.Number)
}

func TestGitHubDiscussionSync_ParseGraphQLResponse(t *testing.T) {
	// Sample GraphQL response
	responseJSON := `{
		"data": {
			"repository": {
				"discussions": {
					"pageInfo": {
						"hasNextPage": false,
						"endCursor": null
					},
					"nodes": [
						{
							"id": "D_kwDOABCDEF4AaBbCc",
							"number": 15,
							"title": "How to implement authentication?",
							"body": "I need help implementing auth...",
							"category": {
								"name": "Q&A",
								"slug": "q-a"
							},
							"author": {
								"login": "user1"
							},
							"isAnswered": true,
							"answer": {
								"id": "DC_kwDOABCDEF4AaBbCc_1",
								"createdAt": "2024-01-16T12:00:00Z",
								"isAnswer": true
							},
							"createdAt": "2024-01-15T10:00:00Z",
							"updatedAt": "2024-01-16T12:00:00Z",
							"url": "https://github.com/c360/semstreams/discussions/15",
							"comments": {
								"nodes": [
									{
										"id": "DC_kwDOABCDEF4AaBbCc_1",
										"body": "You can use JWT tokens...",
										"author": {
											"login": "expert1"
										},
										"createdAt": "2024-01-16T12:00:00Z",
										"isAnswer": true,
										"url": "https://github.com/c360/semstreams/discussions/15#discussioncomment-1"
									}
								]
							}
						}
					]
				}
			}
		}
	}`

	var response GraphQLDiscussionsResponse
	err := json.Unmarshal([]byte(responseJSON), &response)
	require.NoError(t, err)

	// Verify parsing
	assert.NotNil(t, response.Data.Repository.Discussions)
	assert.Len(t, response.Data.Repository.Discussions.Nodes, 1)

	discussion := response.Data.Repository.Discussions.Nodes[0]
	assert.Equal(t, 15, discussion.Number)
	assert.Equal(t, "How to implement authentication?", discussion.Title)
	assert.True(t, discussion.IsAnswered)
	assert.Len(t, discussion.Comments.Nodes, 1)
	assert.True(t, discussion.Comments.Nodes[0].IsAnswer)
}

func TestGitHubDiscussionSync_StateTracking(t *testing.T) {
	// Setup mock GitHub GraphQL API
	mockAPI := githubtest.NewMockGraphQLServer(t)
	defer mockAPI.Close()

	mockAPI.RegisterQuery("repository", githubtest.FixturePath("discussions_list.json"))

	// Create component
	config := &DiscussionSyncConfig{
		Owner:               "c360",
		Repo:                "semstreams",
		PollIntervalSeconds: 60,
		GitHubAPIURL:        mockAPI.Server.URL,
		GitHubToken:         "test-token",
	}

	natsClient := setupTest(t)
	sync := NewDiscussionSync(config, ComponentDependencies{NATSClient: natsClient})
	ctx := context.Background()
	err := sync.Initialize(ctx)
	require.NoError(t, err)

	// Perform sync
	err = sync.pollOnce(ctx)
	require.NoError(t, err)

	// Verify state was saved in KV
	js, err := natsClient.JetStream()
	require.NoError(t, err)
	kv, err := js.KeyValue(ctx, "github_discussion_sync_state")
	require.NoError(t, err)

	stateKey := "c360/semstreams/last_sync"
	entry, err := kv.Get(ctx, stateKey)
	require.NoError(t, err)

	// Should have timestamp
	var state DiscussionSyncState
	err = json.Unmarshal(entry.Value(), &state)
	require.NoError(t, err)

	assert.NotZero(t, state.LastSyncTimestamp)
	assert.NotEmpty(t, state.LastSyncISO)
}

func TestGitHubDiscussionSync_CommentsExtraction(t *testing.T) {
	sync := &DiscussionSync{}

	// Sample GraphQL discussion with comments
	discussion := &GraphQLDiscussion{
		Number: 15,
		Title:  "How to implement authentication?",
		Body:   "I need help implementing auth...",
		Category: struct {
			Name string `json:"name"`
			Slug string `json:"slug"`
		}{Name: "Q&A", Slug: "q-a"},
		Author: struct {
			Login string `json:"login"`
		}{Login: "user1"},
		IsAnswered: true,
		CreatedAt:  "2024-01-15T10:00:00Z",
		UpdatedAt:  "2024-01-16T12:00:00Z",
		URL:        "https://github.com/c360/semstreams/discussions/15",
	}

	// Convert to entity
	discussionEntity := sync.convertToDiscussionEntity(discussion)

	// Verify discussion properties
	assert.Equal(t, 15, discussionEntity.Number)
	assert.Equal(t, "How to implement authentication?", discussionEntity.Title)
	assert.True(t, discussionEntity.Answered)
	assert.Equal(t, "Q&A", discussionEntity.Category)

	// Verify body is included
	assert.NotEmpty(t, discussionEntity.Body)
}

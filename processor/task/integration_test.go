package task

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/c360/semmem/github"
	"github.com/c360/semmem/input/filewatcher"
	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTaskIntegration_FullWorkflow tests the complete task-to-issue workflow
// from file event → task parsing → GitHub issue creation → mapping storage
func TestTaskIntegration_FullWorkflow(t *testing.T) {
	// Setup embedded NATS server with JetStream
	tmpDir, err := os.MkdirTemp("", "task-integration-*")
	require.NoError(t, err)
	t.Cleanup(func() { os.RemoveAll(tmpDir) })

	opts := &server.Options{
		Host:      "127.0.0.1",
		Port:      -1,
		JetStream: true,
		StoreDir:  tmpDir,
	}
	ns, err := server.NewServer(opts)
	require.NoError(t, err)
	go ns.Start()

	if !ns.ReadyForConnections(2 * time.Second) {
		t.Fatal("NATS server not ready")
	}

	nc, err := nats.Connect(ns.ClientURL())
	require.NoError(t, err)

	t.Cleanup(func() {
		nc.Close()
		ns.Shutdown()
	})

	// Create JetStream context for KV
	js, err := nc.JetStream()
	require.NoError(t, err)

	// Create mapping store
	mappingStore, err := NewNATSKVStore(context.Background(), js, "test_task_mappings")
	require.NoError(t, err)

	// Create mock GitHub client
	mockGitHub := github.NewMockClient()
	var createdIssues []*github.Issue
	mockGitHub.OnCreateIssue(func(req github.CreateIssueRequest) (*github.Issue, error) {
		issue := &github.Issue{
			Number: len(createdIssues) + 1,
			Title:  req.Title,
			Body:   req.Body,
			State:  "open",
			URL:    "https://github.com/test/repo/issues/" + string(rune('0'+len(createdIssues)+1)),
		}
		createdIssues = append(createdIssues, issue)
		return issue, nil
	})

	// Create Processor
	config := Config{
		InputSubject:     "semmem.file_events.tasks",
		OutputSubject:    "semmem.task_events",
		Owner:      "test-owner",
		Repo:       "test-repo",
		GitHubToken:      "test-token",
		AutoCreateIssues: true,
		IssueLabels:      []string{"spec-kit", "automated"},
		IssuePrefix:      "[SemMem]",
		MappingKVBucket:  "test_task_mappings",
		SpecPaths:        []string{"../../test/fixtures/speckit"},
	}

	deps := ComponentDependencies{
		GitHubClient: mockGitHub,
		MappingStore: mappingStore,
		NATSClient:   nc,
		Logger:       slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})),
	}

	processor, err := NewProcessor(config, deps)
	require.NoError(t, err)

	err = processor.Initialize()
	require.NoError(t, err)

	// Start processor in background
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		_ = processor.Start(ctx)
	}()
	time.Sleep(200 * time.Millisecond) // Ensure subscription is active

	// Simulate FileWatcher publishing file event
	fixturePath := "../../test/fixtures/speckit/001-jwt-auth/checklists/tasks.md"
	if _, err := os.Stat(fixturePath); os.IsNotExist(err) {
		t.Skip("Fixture file not found")
	}

	event := filewatcher.FileEvent{
		Path:      fixturePath,
		Operation: "created",
		ModTime:   time.Now().UnixMilli(),
	}

	eventJSON, err := json.Marshal(event)
	require.NoError(t, err)

	// Publish file event
	err = nc.Publish("semmem.file_events.tasks", eventJSON)
	require.NoError(t, err)

	// Ensure message is delivered
	err = nc.Flush()
	require.NoError(t, err)

	// Wait for processing
	time.Sleep(1 * time.Second)

	// Verify GitHub issues were created
	assert.Greater(t, len(createdIssues), 0, "Should create GitHub issues")
	assert.Equal(t, 23, len(createdIssues), "Should create issue for each uncompleted task")

	// Verify issue format
	firstIssue := createdIssues[0]
	assert.Contains(t, firstIssue.Title, "[SemMem]", "Should have prefix")
	assert.Contains(t, firstIssue.Title, "Create JWT token generation service", "Should have task text")
	assert.Contains(t, firstIssue.Body, "001-jwt-auth", "Should reference spec")
	assert.Contains(t, firstIssue.Body, "spec-kit task checklist", "Should have footer")

	// Verify mappings were stored
	mappings, err := mappingStore.ListBySpec(context.Background(), "001-jwt-auth")
	require.NoError(t, err)
	assert.Equal(t, 23, len(mappings), "Should have mapping for each created issue")

	// Verify mapping content
	firstMapping := mappings[0]
	assert.NotEmpty(t, firstMapping.TaskHash, "Should have task hash")
	assert.Equal(t, "001-jwt-auth", firstMapping.SpecID, "Should have spec ID")
	assert.NotEmpty(t, firstMapping.IssueNumber, "Should have issue number")
	assert.NotEmpty(t, firstMapping.IssueURL, "Should have issue URL")

	// Test idempotency: publish same event again
	err = nc.Publish("semmem.file_events.tasks", eventJSON)
	require.NoError(t, err)
	err = nc.Flush()
	require.NoError(t, err)

	time.Sleep(500 * time.Millisecond)

	// Verify no duplicate issues created
	assert.Equal(t, 23, len(createdIssues), "Should not create duplicate issues")

	// Stop processor
	cancel()
	err = processor.Stop(1 * time.Second)
	assert.NoError(t, err)
}

// TestTaskIntegration_MetadataParsing tests that task metadata is properly
// extracted and included in GitHub issues
func TestTaskIntegration_MetadataParsing(t *testing.T) {
	// Setup embedded NATS server with JetStream
	tmpDir, err := os.MkdirTemp("", "task-integration-*")
	require.NoError(t, err)
	t.Cleanup(func() { os.RemoveAll(tmpDir) })

	opts := &server.Options{
		Host:      "127.0.0.1",
		Port:      -1,
		JetStream: true,
		StoreDir:  tmpDir,
	}
	ns, err := server.NewServer(opts)
	require.NoError(t, err)
	go ns.Start()

	if !ns.ReadyForConnections(2 * time.Second) {
		t.Fatal("NATS server not ready")
	}

	nc, err := nats.Connect(ns.ClientURL())
	require.NoError(t, err)

	t.Cleanup(func() {
		nc.Close()
		ns.Shutdown()
	})

	// Create JetStream context for KV
	js, err := nc.JetStream()
	require.NoError(t, err)

	// Create mapping store
	mappingStore, err := NewNATSKVStore(context.Background(), js, "test_metadata_mappings")
	require.NoError(t, err)

	// Create mock GitHub client
	mockGitHub := github.NewMockClient()
	var capturedRequests []github.CreateIssueRequest
	mockGitHub.OnCreateIssue(func(req github.CreateIssueRequest) (*github.Issue, error) {
		capturedRequests = append(capturedRequests, req)
		return &github.Issue{
			Number: len(capturedRequests),
			Title:  req.Title,
			Body:   req.Body,
			State:  "open",
			URL:    "https://github.com/test/repo/issues/" + string(rune('0'+len(capturedRequests))),
		}, nil
	})

	// Create Processor
	config := Config{
		InputSubject:     "semmem.file_events.metadata",
		OutputSubject:    "semmem.task_events",
		Owner:      "test-owner",
		Repo:       "test-repo",
		GitHubToken:      "test-token",
		AutoCreateIssues: true,
		IssueLabels:      []string{"spec-kit"},
		IssuePrefix:      "[Test]",
		MappingKVBucket:  "test_metadata_mappings",
		SpecPaths:        []string{"../../test/fixtures/speckit"},
	}

	deps := ComponentDependencies{
		GitHubClient: mockGitHub,
		MappingStore: mappingStore,
		NATSClient:   nc,
		Logger:       slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})),
	}

	processor, err := NewProcessor(config, deps)
	require.NoError(t, err)

	err = processor.Initialize()
	require.NoError(t, err)

	// Start processor
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		_ = processor.Start(ctx)
	}()
	time.Sleep(200 * time.Millisecond)

	// Simulate file event for fixture with rich metadata
	fixturePath := "../../test/fixtures/speckit/002-rate-limiting/checklists/implementation.md"
	if _, err := os.Stat(fixturePath); os.IsNotExist(err) {
		t.Skip("Fixture file not found")
	}

	event := filewatcher.FileEvent{
		Path:      fixturePath,
		Operation: "created",
		ModTime:   time.Now().UnixMilli(),
	}

	eventJSON, err := json.Marshal(event)
	require.NoError(t, err)

	err = nc.Publish("semmem.file_events.metadata", eventJSON)
	require.NoError(t, err)
	err = nc.Flush()
	require.NoError(t, err)

	time.Sleep(1 * time.Second)

	// Verify issues created with metadata
	require.Greater(t, len(capturedRequests), 0, "Should create issues")

	// Find the P1 Redis task
	var redisTask *github.CreateIssueRequest
	for i := range capturedRequests {
		if hasLabel(capturedRequests[i].Labels, "priority:p1") {
			redisTask = &capturedRequests[i]
			break
		}
	}

	require.NotNil(t, redisTask, "Should find P1 Redis task")

	// Verify priority label
	assert.Contains(t, redisTask.Labels, "priority:p1", "Should have priority label")
	assert.Contains(t, redisTask.Labels, "spec-kit", "Should have default label")

	// Verify body includes metadata
	assert.Contains(t, redisTask.Body, "Priority", "Body should mention priority")
	assert.Contains(t, redisTask.Body, "002-rate-limiting", "Body should reference spec")

	// Stop processor
	cancel()
	err = processor.Stop(1 * time.Second)
	assert.NoError(t, err)
}

// Helper function
func hasLabel(labels []string, label string) bool {
	for _, v := range labels {
		if v == label {
			return true
		}
	}
	return false
}

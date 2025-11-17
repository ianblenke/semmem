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

// setupTest creates test dependencies
func setupTest(t *testing.T) (*Processor, *github.MockClient, *MockMappingStore, *nats.Conn) {
	t.Helper()

	// Start embedded NATS server
	opts := &server.Options{
		Host: "127.0.0.1",
		Port: -1, // Random port
	}
	ns, err := server.NewServer(opts)
	require.NoError(t, err)
	go ns.Start()

	if !ns.ReadyForConnections(2 * time.Second) {
		t.Fatal("NATS server not ready")
	}

	// Connect to NATS
	nc, err := nats.Connect(ns.ClientURL())
	require.NoError(t, err)

	// Cleanup in reverse order: close connection, then shut down server
	t.Cleanup(func() {
		nc.Close()
		ns.Shutdown()
	})

	// Create mocks
	mockGitHub := github.NewMockClient()
	mockMappings := NewMockMappingStore()

	// Create processor
	config := Config{
		InputSubject:     "test.tasks",
		OutputSubject:    "test.task_events",
		Owner:            "test-owner",
		Repo:             "test-repo",
		GitHubToken:      "test-token",
		AutoCreateIssues: true,
		IssueLabels:      []string{"spec-kit", "automated"},
		IssuePrefix:      "[Test]",
		MappingKVBucket:  "test_mappings",
		SpecPaths:        []string{"../../test/fixtures/speckit"},
	}

	deps := ComponentDependencies{
		GitHubClient: mockGitHub,
		MappingStore: mockMappings,
		NATSClient:   nc,
		Logger:       slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})),
	}

	processor, err := NewProcessor(config, deps)
	require.NoError(t, err)

	return processor, mockGitHub, mockMappings, nc
}

func TestNewProcessor(t *testing.T) {
	mockGitHub := github.NewMockClient()
	mockMappings := NewMockMappingStore()
	nc, _ := nats.Connect(nats.DefaultURL)
	defer nc.Close()

	config := Config{
		InputSubject:    "test.tasks",
		Owner:           "test",
		Repo:            "repo",
		GitHubToken:     "token",
		MappingKVBucket: "bucket",
	}

	deps := ComponentDependencies{
		GitHubClient: mockGitHub,
		MappingStore: mockMappings,
		NATSClient:   nc,
		Logger:       slog.Default(),
	}

	processor, err := NewProcessor(config, deps)
	require.NoError(t, err)
	assert.NotNil(t, processor)
}

func TestProcessor_Initialize(t *testing.T) {
	processor, _, _, _ := setupTest(t)

	err := processor.Initialize()
	assert.NoError(t, err)
}

func TestProcessor_ProcessChecklistFile(t *testing.T) {
	processor, mockGitHub, mockMappings, _ := setupTest(t)

	err := processor.Initialize()
	require.NoError(t, err)

	// Track created issues
	var createdIssues []*github.Issue
	mockGitHub.OnCreateIssue(func(req github.CreateIssueRequest) (*github.Issue, error) {
		issue := &github.Issue{
			Number: len(createdIssues) + 1,
			Title:  req.Title,
			Body:   req.Body,
			State:  "open",
			URL:    "https://github.com/test/repo/issues/1",
		}
		createdIssues = append(createdIssues, issue)
		return issue, nil
	})

	// Process real test fixture
	fixturePath := "../../test/fixtures/speckit/001-jwt-auth/checklists/tasks.md"
	if _, err := os.Stat(fixturePath); os.IsNotExist(err) {
		t.Skip("Fixture file not found")
	}

	err = processor.processChecklistFile(fixturePath)
	require.NoError(t, err)

	// Verify issues were created
	assert.Greater(t, len(createdIssues), 0, "Should create at least one issue")
	assert.Greater(t, mockGitHub.GetCreateIssueCallCount(), 0)

	// Verify mappings were stored
	mappings, err := mockMappings.ListBySpec(context.Background(), "001-jwt-auth")
	require.NoError(t, err)
	assert.Equal(t, len(createdIssues), len(mappings), "Should have mapping for each issue")

	// Verify issue content
	firstIssue := createdIssues[0]
	assert.Contains(t, firstIssue.Title, "[Test]", "Should have prefix")
	assert.Contains(t, firstIssue.Body, "001-jwt-auth", "Should reference spec")
	assert.Contains(t, firstIssue.Body, "spec-kit task checklist", "Should have footer")
}

func TestProcessor_Idempotency(t *testing.T) {
	processor, mockGitHub, mockMappings, _ := setupTest(t)

	err := processor.Initialize()
	require.NoError(t, err)

	fixturePath := "../../test/fixtures/speckit/001-jwt-auth/checklists/tasks.md"
	if _, err := os.Stat(fixturePath); os.IsNotExist(err) {
		t.Skip("Fixture file not found")
	}

	// Process once
	err = processor.processChecklistFile(fixturePath)
	require.NoError(t, err)

	firstCallCount := mockGitHub.GetCreateIssueCallCount()
	assert.Greater(t, firstCallCount, 0)

	// Process again (should not create duplicate issues)
	err = processor.processChecklistFile(fixturePath)
	require.NoError(t, err)

	secondCallCount := mockGitHub.GetCreateIssueCallCount()
	assert.Equal(t, firstCallCount, secondCallCount, "Should not create duplicate issues")

	// Verify mappings still valid
	mappings, err := mockMappings.ListBySpec(context.Background(), "001-jwt-auth")
	require.NoError(t, err)
	assert.Equal(t, firstCallCount, len(mappings))
}

func TestProcessor_HandleFileEvent(t *testing.T) {
	processor, mockGitHub, _, nc := setupTest(t)

	err := processor.Initialize()
	require.NoError(t, err)

	// Start processor in background
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		_ = processor.Start(ctx)
	}()
	time.Sleep(200 * time.Millisecond) // Ensure subscription is active

	// Create file event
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

	// Publish event
	err = nc.Publish("test.tasks", eventJSON)
	require.NoError(t, err)

	// Ensure message is delivered
	err = nc.Flush()
	require.NoError(t, err)

	// Wait for processing
	time.Sleep(500 * time.Millisecond)

	// Verify issues were created
	assert.Greater(t, mockGitHub.GetCreateIssueCallCount(), 0, "Should process file event")

	// Stop processor
	cancel()
	err = processor.Stop(1 * time.Second)
	assert.NoError(t, err)
}

func TestProcessor_MetadataExtraction(t *testing.T) {
	processor, mockGitHub, _, _ := setupTest(t)

	err := processor.Initialize()
	require.NoError(t, err)

	var capturedReq github.CreateIssueRequest
	mockGitHub.OnCreateIssue(func(req github.CreateIssueRequest) (*github.Issue, error) {
		capturedReq = req
		return &github.Issue{Number: 1, Title: req.Title}, nil
	})

	// Create test task with metadata
	task := Task{
		Text:      "Set up Redis cluster",
		Priority:  "P1",
		Assignee:  "ops-team",
		Labels:    []string{"backend", "infrastructure"},
		Estimate:  "2 days",
		DependsOn: []string{"#125"},
		FilePath:  "test.md",
		LineNum:   5,
		Hash:      "test-hash",
	}

	taskFile := &File{
		Path:   "test/checklists/tasks.md",
		SpecID: "test-spec",
	}

	err = processor.processTask(&task, taskFile)
	require.NoError(t, err)

	// Verify metadata was included
	assert.Contains(t, capturedReq.Title, "Set up Redis cluster")
	assert.Contains(t, capturedReq.Labels, "backend")
	assert.Contains(t, capturedReq.Labels, "infrastructure")
	assert.Contains(t, capturedReq.Labels, "priority:p1")
	assert.Contains(t, capturedReq.Assignees, "ops-team")
	assert.Contains(t, capturedReq.Body, "Priority")
	assert.Contains(t, capturedReq.Body, "Estimate")
	assert.Contains(t, capturedReq.Body, "Depends On")
}

func TestProcessor_AutoCreateDisabled(t *testing.T) {
	processor, mockGitHub, _, _ := setupTest(t)

	// Disable auto-create
	processor.config.AutoCreateIssues = false

	err := processor.Initialize()
	require.NoError(t, err)

	fixturePath := "../../test/fixtures/speckit/001-jwt-auth/checklists/tasks.md"
	if _, err := os.Stat(fixturePath); os.IsNotExist(err) {
		t.Skip("Fixture file not found")
	}

	err = processor.processChecklistFile(fixturePath)
	require.NoError(t, err)

	// Should not create any issues
	assert.Equal(t, 0, mockGitHub.GetCreateIssueCallCount())
}

func TestIsChecklistFile(t *testing.T) {
	processor, _, _, _ := setupTest(t)

	tests := []struct {
		path     string
		expected bool
	}{
		{".specify/specs/001-auth/checklists/tasks.md", false}, // Not in SpecPaths
		{"../../test/fixtures/speckit/001-auth/checklists/tasks.md", true},
		{"../../test/fixtures/speckit/001-auth/spec.md", false}, // Not in checklists dir
		{"random/file.md", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			result := processor.isChecklistFile(tt.path)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestProcessor_HandleDeletedChecklist(t *testing.T) {
	processor, mockGitHub, mockMappings, _ := setupTest(t)

	err := processor.Initialize()
	require.NoError(t, err)

	// Setup: Create some mappings for the spec
	specID := "001-jwt-auth"
	checklistPath := "../../test/fixtures/speckit/001-jwt-auth/checklists/tasks.md"

	mapping1 := &Mapping{
		TaskHash:    "hash1",
		SpecID:      specID,
		IssueNumber: 42,
		TaskText:    "Test task 1",
	}
	mapping2 := &Mapping{
		TaskHash:    "hash2",
		SpecID:      specID,
		IssueNumber: 43,
		TaskText:    "Test task 2",
	}

	mockMappings.Put(context.Background(), mapping1)
	mockMappings.Put(context.Background(), mapping2)

	// Create mock issues in GitHub client
	mockGitHub.SetIssue(42, &github.Issue{
		Number: 42,
		Title:  "Test task 1",
		State:  "open",
	})
	mockGitHub.SetIssue(43, &github.Issue{
		Number: 43,
		Title:  "Test task 2",
		State:  "open",
	})

	// Act: Handle deleted checklist
	err = processor.handleDeletedChecklist(checklistPath)
	require.NoError(t, err)

	// Assert: Both issues should be updated with stale label
	assert.Equal(t, 2, mockGitHub.GetUpdateIssueCallCount(), "Should update 2 issues")

	// Assert: Both issues should have comments added
	assert.Equal(t, 2, mockGitHub.GetAddCommentCallCount(), "Should add 2 comments")
}

func TestProcessor_HandleDeletedChecklist_NoMappings(t *testing.T) {
	processor, mockGitHub, _, _ := setupTest(t)

	err := processor.Initialize()
	require.NoError(t, err)

	checklistPath := "../../test/fixtures/speckit/999-nonexistent/checklists/tasks.md"

	// Act: Handle deleted checklist with no mappings
	err = processor.handleDeletedChecklist(checklistPath)
	require.NoError(t, err)

	// Assert: No issues should be updated
	assert.Equal(t, 0, mockGitHub.GetUpdateIssueCallCount(), "Should not update any issues")
	assert.Equal(t, 0, mockGitHub.GetAddCommentCallCount(), "Should not add any comments")
}

func TestProcessor_HandleDeletedChecklist_NoGitHubClient(t *testing.T) {
	processor, _, mockMappings, _ := setupTest(t)

	err := processor.Initialize()
	require.NoError(t, err)

	// Remove GitHub client AFTER initialize to simulate disabled GitHub integration
	processor.githubClient = nil

	// Setup: Create a mapping
	specID := "001-jwt-auth"
	checklistPath := "../../test/fixtures/speckit/001-jwt-auth/checklists/tasks.md"

	mapping := &Mapping{
		TaskHash:    "hash1",
		SpecID:      specID,
		IssueNumber: 42,
		TaskText:    "Test task",
	}
	mockMappings.Put(context.Background(), mapping)

	// Act: Handle deleted checklist without GitHub client
	err = processor.handleDeletedChecklist(checklistPath)
	require.NoError(t, err)

	// Should not panic or error - just skip GitHub operations
}

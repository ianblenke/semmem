package task

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseFile_Simple(t *testing.T) {
	content := []byte(`# Implementation Tasks

## Phase 1

- [ ] Create JWT token generation service
- [ ] Implement token signing
- [x] This task is complete (should be skipped)
- [ ] Write unit tests for token generation

## Phase 2

- [ ] Create JWT validation middleware
`)

	taskFile, err := ParseFile(content, "test/001-auth/checklists/tasks.md")
	require.NoError(t, err)
	require.NotNil(t, taskFile)

	// Should only parse uncompleted tasks
	assert.Len(t, taskFile.Tasks, 4)

	// Check first task
	task := taskFile.Tasks[0]
	assert.Equal(t, "Create JWT token generation service", task.Text)
	assert.NotEmpty(t, task.Hash)
	assert.Equal(t, "test/001-auth/checklists/tasks.md", task.FilePath)
}

func TestParseFile_WithMetadata(t *testing.T) {
	content := []byte(`# Tasks

- [ ] **P1** Set up Redis cluster
  - Assignee: @ops-team
  - Estimate: 2 days

- [ ] **P2** Create rate limit middleware
  - Labels: backend, middleware
  - Depends on: #125
`)

	taskFile, err := ParseFile(content, "test/002-rate/checklists/impl.md")
	require.NoError(t, err)

	assert.Len(t, taskFile.Tasks, 2)

	// First task with metadata
	task1 := taskFile.Tasks[0]
	assert.Equal(t, "P1", task1.Priority)
	assert.Equal(t, "ops-team", task1.Assignee)
	assert.Equal(t, "2 days", task1.Estimate)
	assert.Contains(t, task1.Text, "Set up Redis cluster")

	// Second task
	task2 := taskFile.Tasks[1]
	assert.Equal(t, "P2", task2.Priority)
	assert.Contains(t, task2.Labels, "backend")
	assert.Contains(t, task2.Labels, "middleware")
	assert.Contains(t, task2.DependsOn, "#125")
}

func TestExtractSpecID(t *testing.T) {
	tests := []struct {
		path     string
		expected string
	}{
		{".specify/specs/001-jwt-auth/checklists/tasks.md", "001-jwt-auth"},
		{"test/fixtures/speckit/002-rate-limiting/checklists/impl.md", "002-rate-limiting"},
		{"specs/001-auth/checklists/tasks.md", "001-auth"},
		{"invalid/path.md", ""},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			result := extractSpecID(tt.path)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestBuildSpecPath(t *testing.T) {
	tests := []struct {
		checklistPath string
		expected      string
	}{
		{".specify/specs/001-auth/checklists/tasks.md", ".specify/specs/001-auth/spec.md"},
		{"test/002-rate/checklists/impl.md", "test/002-rate/spec.md"},
		{"invalid.md", ""},
	}

	for _, tt := range tests {
		t.Run(tt.checklistPath, func(t *testing.T) {
			result := buildSpecPath(tt.checklistPath)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestComputeTaskHash(t *testing.T) {
	tests := []struct {
		text1 string
		text2 string
		same  bool
	}{
		{"Create JWT service", "Create JWT service", true},
		{"Create JWT service", "create jwt service", true}, // Case insensitive
		{"Create  JWT   service", "Create JWT service", true}, // Extra spaces
		{"Create JWT service", "Create NATS service", false},
	}

	for _, tt := range tests {
		hash1 := computeTaskHash(tt.text1)
		hash2 := computeTaskHash(tt.text2)

		if tt.same {
			assert.Equal(t, hash1, hash2, "Hashes should match for: %s vs %s", tt.text1, tt.text2)
		} else {
			assert.NotEqual(t, hash1, hash2, "Hashes should differ for: %s vs %s", tt.text1, tt.text2)
		}
	}
}

// TestParseFile_RealFixture tests parsing actual test fixture files
func TestParseFile_RealFixture(t *testing.T) {
	fixturePath := "../../test/fixtures/speckit/001-jwt-auth/checklists/tasks.md"

	// Check if fixture exists
	if _, err := os.Stat(fixturePath); os.IsNotExist(err) {
		t.Skip("Fixture file not found, skipping test")
	}

	content, err := os.ReadFile(fixturePath)
	require.NoError(t, err)

	taskFile, err := ParseFile(content, fixturePath)
	require.NoError(t, err)
	require.NotNil(t, taskFile)

	// Should have parsed multiple tasks
	assert.Greater(t, len(taskFile.Tasks), 0, "Should parse at least one task")

	// Spec ID should be extracted
	assert.Equal(t, "001-jwt-auth", taskFile.SpecID)

	// All tasks should have hashes
	for i, task := range taskFile.Tasks {
		assert.NotEmpty(t, task.Hash, "Task %d should have hash", i)
		assert.NotEmpty(t, task.Text, "Task %d should have text", i)
	}
}

func TestParseFile_RealFixtureWithMetadata(t *testing.T) {
	fixturePath := "../../test/fixtures/speckit/002-rate-limiting/checklists/implementation.md"

	if _, err := os.Stat(fixturePath); os.IsNotExist(err) {
		t.Skip("Fixture file not found, skipping test")
	}

	content, err := os.ReadFile(fixturePath)
	require.NoError(t, err)

	taskFile, err := ParseFile(content, fixturePath)
	require.NoError(t, err)

	// Should parse tasks with priorities
	foundP1 := false
	foundP2 := false
	foundP3 := false

	for _, task := range taskFile.Tasks {
		switch task.Priority {
		case "P1":
			foundP1 = true
		case "P2":
			foundP2 = true
		case "P3":
			foundP3 = true
		}

		// Should have extracted assignees where present
		// Should have extracted labels where present
		// Should have extracted dependencies where present
	}

	assert.True(t, foundP1, "Should find P1 tasks")
	assert.True(t, foundP2, "Should find P2 tasks")
	assert.True(t, foundP3, "Should find P3 tasks")
}

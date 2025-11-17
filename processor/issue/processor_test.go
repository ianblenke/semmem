package issue

import (
	"context"
	"encoding/json"
	"log/slog"
	"testing"
	"time"

	"github.com/c360/semmem/entity"
	"github.com/c360/semmem/test"
	githubtest "github.com/c360/semmem/test/github"
	"github.com/c360/semstreams/natsclient"
	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupTest creates NATS client for tests
func setupTest(t *testing.T) *natsclient.Client {
	t.Helper()
	tc := test.GetSharedNATSClient(t)
	return tc.Client
}

func TestProcessor_Initialize(t *testing.T) {
	natsClient := setupTest(t)

	config := &ProcessorConfig{
		InputSubject:  "issues.github.updated",
		OutputSubject: "graph.events",
	}

	deps := ComponentDependencies{
		NATSClient: natsClient,
		Logger:     slog.Default(),
	}
	processor := NewProcessor(config, deps)
	require.NotNil(t, processor)

	ctx := context.Background()
	err := processor.Initialize(ctx)
	require.NoError(t, err)
}

func TestProcessor_ParseIssue(t *testing.T) {
	natsClient := setupTest(t)

	config := &ProcessorConfig{
		InputSubject:  "issues.github.updated",
		OutputSubject: "graph.events",
	}

	deps := ComponentDependencies{
		NATSClient: natsClient,
		Logger:     slog.Default(),
	}
	processor := NewProcessor(config, deps)
	ctx := context.Background()
	err := processor.Initialize(ctx)
	require.NoError(t, err)

	// Load issue fixture
	issue := githubtest.LoadIssueFixture(t, "issue_with_spec_refs.json")

	// Convert to IssueEntity
	issueEntity := convertGitHubIssueToEntity(issue)
	issueJSON, err := json.Marshal(issueEntity)
	require.NoError(t, err)

	// Subscribe to output
	eventCh := make(chan *nats.Msg, 10)
	nc := natsClient.GetConnection()
	sub, err := nc.Subscribe(config.OutputSubject, func(msg *nats.Msg) {
		eventCh <- msg
	})
	require.NoError(t, err)
	defer sub.Unsubscribe()

	// Start processor
	go func() {
		_ = processor.Start(ctx)
	}()
	time.Sleep(100 * time.Millisecond)

	// Publish issue event
	err = nc.Publish(config.InputSubject, issueJSON)
	require.NoError(t, err)

	// Wait for output event
	timeout := time.After(2 * time.Second)
	var receivedEvent *nats.Msg
	select {
	case receivedEvent = <-eventCh:
		// Got event
	case <-timeout:
		t.Fatal("Timeout waiting for graph event")
	}

	require.NotNil(t, receivedEvent)

	// Stop processor
	err = processor.Stop(ctx)
	require.NoError(t, err)
}

func TestProcessor_ExtractSpecReferences(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		expected []string
	}{
		{
			name:     "Single spec reference",
			body:     "Implements docs/specs/auth.md",
			expected: []string{"docs/specs/auth.md"},
		},
		{
			name:     "Multiple spec references",
			body:     "See docs/specs/auth.md and docs/specs/storage.md for details",
			expected: []string{"docs/specs/auth.md", "docs/specs/storage.md"},
		},
		{
			name:     "Backtick spec reference",
			body:     "As described in `docs/specs/auth.md`",
			expected: []string{"docs/specs/auth.md"},
		},
		{
			name:     "No spec references",
			body:     "This is a simple issue with no references",
			expected: []string{},
		},
	}

	processor := &Processor{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			refs := processor.extractSpecReferences(tt.body)
			assert.Equal(t, tt.expected, refs)
		})
	}
}

func TestProcessor_ExtractReferences(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		expected []Ref
	}{
		{
			name: "Implements reference",
			body: "Implements #42",
			expected: []Ref{
				{Number: 42, Relationship: "implements"},
			},
		},
		{
			name: "Fixes reference",
			body: "Fixes #41",
			expected: []Ref{
				{Number: 41, Relationship: "fixes"},
			},
		},
		{
			name: "Blocks reference",
			body: "Blocks #43",
			expected: []Ref{
				{Number: 43, Relationship: "blocks"},
			},
		},
		{
			name: "Multiple references",
			body: "Implements #42\nFixes #41\nBlocks #43",
			expected: []Ref{
				{Number: 42, Relationship: "implements"},
				{Number: 41, Relationship: "fixes"},
				{Number: 43, Relationship: "blocks"},
			},
		},
		{
			name:     "No issue references",
			body:     "This is a simple issue",
			expected: []Ref{},
		},
	}

	processor := &Processor{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			refs := processor.extractReferences(tt.body)
			assert.Equal(t, tt.expected, refs)
		})
	}
}

func TestProcessor_ExtractDiscussionReferences(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		expected []int
	}{
		{
			name:     "Simple discussion reference",
			body:     "See discussion #15",
			expected: []int{15},
		},
		{
			name:     "Multiple discussion references",
			body:     "See discussion #15 and discussion #20",
			expected: []int{15, 20},
		},
		{
			name:     "No discussion references",
			body:     "This is a simple issue",
			expected: []int{},
		},
	}

	processor := &Processor{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			refs := processor.extractDiscussionReferences(tt.body)
			assert.Equal(t, tt.expected, refs)
		})
	}
}

func TestProcessor_CreateRelationships(t *testing.T) {
	processor := &Processor{}

	issueEntity := &entity.IssueEntity{
		EntityID: "org.semmem.github.issues.42",
		Type:     string(entity.TypeIssue),
		Number:   42,
		Title:    "Test Issue",
		Body:     "Implements docs/specs/auth.md\nBlocks #43\nSee discussion #15",
	}

	relationships := processor.createRelationships(issueEntity)

	// Should have 3 relationships: spec, issue, discussion
	assert.Len(t, relationships, 3)

	// Check spec relationship
	specRel := findRelationship(relationships, "org.semmem.specs.auth.md")
	require.NotNil(t, specRel, "Should have spec relationship")
	assert.Equal(t, "implements", specRel.Predicate)

	// Check issue relationship
	issueRel := findRelationship(relationships, "org.semmem.github.issues.43")
	require.NotNil(t, issueRel, "Should have issue relationship")
	assert.Equal(t, "blocks", issueRel.Predicate)

	// Check discussion relationship
	discussionRel := findRelationship(relationships, "org.semmem.github.discussions.15")
	require.NotNil(t, discussionRel, "Should have discussion relationship")
	assert.Equal(t, "references", discussionRel.Predicate)
}

// Helper functions

func findRelationship(rels []Relationship, objectID string) *Relationship {
	for _, rel := range rels {
		if rel.Object == objectID {
			return &rel
		}
	}
	return nil
}

func convertGitHubIssueToEntity(issue *githubtest.Issue) *entity.IssueEntity {
	labels := make([]string, len(issue.Labels))
	for i, label := range issue.Labels {
		labels[i] = label.Name
	}

	assignees := make([]string, len(issue.Assignees))
	for i, assignee := range issue.Assignees {
		assignees[i] = assignee.Login
	}

	createdAt, _ := time.Parse(time.RFC3339, issue.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, issue.UpdatedAt)

	var closedAt int64
	if issue.ClosedAt != nil {
		t, _ := time.Parse(time.RFC3339, *issue.ClosedAt)
		closedAt = t.Unix()
	}

	return &entity.IssueEntity{
		EntityID:    "org.semmem.github.issues." + string(rune(issue.Number)),
		Type:        string(entity.TypeIssue),
		Number:      issue.Number,
		Title:       issue.Title,
		State:       issue.State,
		Author:      issue.User.Login,
		Assignees:   assignees,
		Labels:      labels,
		CreatedAt:   createdAt.Unix(),
		UpdatedAt:   updatedAt.Unix(),
		ClosedAt:    closedAt,
		Body:        issue.Body,
		ExternalURL: issue.HTMLURL,
	}
}

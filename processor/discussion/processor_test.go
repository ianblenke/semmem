package discussion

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
		InputSubject:  "discussions.github.updated",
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

func TestProcessor_ParseDiscussion(t *testing.T) {
	natsClient := setupTest(t)

	config := &ProcessorConfig{
		InputSubject:  "discussions.github.updated",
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

	// Load discussion fixture
	discussion := githubtest.LoadDiscussionFixture(t, "discussion_with_answer.json")

	// Convert to DiscussionEntity
	discussionEntity := convertGitHubDiscussionToEntity(discussion)
	discussionJSON, err := json.Marshal(discussionEntity)
	require.NoError(t, err)

	// Subscribe to output
	eventCh := make(chan *nats.Msg, 20)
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

	// Publish discussion event
	err = nc.Publish(config.InputSubject, discussionJSON)
	require.NoError(t, err)

	// Wait for output events (should get multiple: relationships from discussion and comments)
	timeout := time.After(2 * time.Second)
	eventsReceived := 0
	for eventsReceived < 1 {
		select {
		case <-eventCh:
			eventsReceived++
		case <-timeout:
			t.Fatalf("Timeout waiting for graph events, got %d", eventsReceived)
		}
	}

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
			body:     "See docs/specs/auth.md for details",
			expected: []string{"docs/specs/auth.md"},
		},
		{
			name:     "Multiple spec references",
			body:     "Check docs/specs/auth.md and docs/specs/storage.md",
			expected: []string{"docs/specs/auth.md", "docs/specs/storage.md"},
		},
		{
			name:     "No spec references",
			body:     "This is a simple discussion",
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

func TestProcessor_ExtractIssueReferences(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		expected []int
	}{
		{
			name:     "Simple issue reference",
			body:     "See issue #42",
			expected: []int{42},
		},
		{
			name:     "Multiple issue references",
			body:     "Related to #42 and #43",
			expected: []int{42, 43},
		},
		{
			name:     "No issue references",
			body:     "This is a simple discussion",
			expected: []int{},
		},
	}

	processor := &Processor{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			refs := processor.extractIssueReferences(tt.body)
			assert.Equal(t, tt.expected, refs)
		})
	}
}

func TestProcessor_ExtractPRReferences(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		expected []int
	}{
		{
			name:     "Simple PR reference",
			body:     "See PR #123",
			expected: []int{123},
		},
		{
			name:     "Multiple PR references",
			body:     "Check PR #123 and #124",
			expected: []int{123, 124},
		},
		{
			name:     "No PR references",
			body:     "This is a simple discussion",
			expected: []int{},
		},
	}

	processor := &Processor{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			refs := processor.extractPRReferences(tt.body)
			assert.Equal(t, tt.expected, refs)
		})
	}
}

func TestProcessor_CreateRelationships(t *testing.T) {
	processor := &Processor{}

	discussionEntity := &entity.DiscussionEntity{
		EntityID: "org.semmem.github.discussions.15",
		Type:     string(entity.TypeDiscussion),
		Number:   15,
		Title:    "How to implement authentication?",
		Body:     "See docs/specs/auth.md\nRelated to issue #42\nCheck PR #123",
	}

	relationships := processor.createRelationships(discussionEntity)

	// Should have 3 relationships: spec, issue, PR
	assert.Len(t, relationships, 3)

	// Check spec relationship
	specRel := findRelationship(relationships, "org.semmem.specs.auth.md")
	require.NotNil(t, specRel, "Should have spec relationship")
	assert.Equal(t, "references", specRel.Predicate)

	// Check issue relationship
	issueRel := findRelationship(relationships, "org.semmem.github.issues.42")
	require.NotNil(t, issueRel, "Should have issue relationship")
	assert.Equal(t, "references", issueRel.Predicate)

	// Check PR relationship
	prRel := findRelationship(relationships, "org.semmem.github.prs.123")
	require.NotNil(t, prRel, "Should have PR relationship")
	assert.Equal(t, "references", prRel.Predicate)
}

func TestProcessor_ExtractComments(t *testing.T) {
	processor := &Processor{}

	// Load discussion with comments
	discussion := githubtest.LoadDiscussionFixture(t, "discussion_with_answer.json")

	// Convert to entity
	discussionEntity := convertGitHubDiscussionToEntity(discussion)

	// Extract comments from the raw fixture
	comments := processor.extractComments(discussion, discussionEntity.EntityID)

	// Should have 2 comments
	assert.Len(t, comments, 2)

	// Check first comment
	assert.Equal(t, "org.semmem.github.discussions.15.comments.DC_kwDOGHOPBc4AQdef", comments[0].EntityID)
	assert.Equal(t, "helper1", comments[0].Author)
	assert.False(t, comments[0].IsAnswer)

	// Check second comment (answer)
	assert.Equal(t, "org.semmem.github.discussions.15.comments.DC_kwDOGHOPBc4AQabc", comments[1].EntityID)
	assert.Equal(t, "expert_maintainer", comments[1].Author)
	assert.True(t, comments[1].IsAnswer)
}

func TestProcessor_CreateAnswerRelationship(t *testing.T) {
	processor := &Processor{}

	discussionEntity := &entity.DiscussionEntity{
		EntityID: "org.semmem.github.discussions.15",
		Number:   15,
		Answered: true,
	}

	commentEntity := &entity.DiscussionCommentEntity{
		EntityID:         "org.semmem.github.discussions.15.comments.answer1",
		ParentDiscussion: "org.semmem.github.discussions.15",
		IsAnswer:         true,
	}

	rel := processor.createAnswerRelationship(discussionEntity, commentEntity)

	require.NotNil(t, rel)
	assert.Equal(t, discussionEntity.EntityID, rel.Subject)
	assert.Equal(t, "answered_by", rel.Predicate)
	assert.Equal(t, commentEntity.EntityID, rel.Object)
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

func convertGitHubDiscussionToEntity(discussion *githubtest.Discussion) *entity.DiscussionEntity {
	createdAt, _ := time.Parse(time.RFC3339, discussion.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, discussion.UpdatedAt)

	return &entity.DiscussionEntity{
		EntityID:    "org.semmem.github.discussions.15",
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

package pr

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
		InputSubject:  "prs.github.updated",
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

func TestProcessor_ParsePR(t *testing.T) {
	natsClient := setupTest(t)

	config := &ProcessorConfig{
		InputSubject:  "prs.github.updated",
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

	// Load PR fixture
	pr := githubtest.LoadPRFixture(t, "pr_with_reviews.json")

	// Convert to PREntity
	prEntity := convertGitHubPRToEntity(pr)
	prJSON, err := json.Marshal(prEntity)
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

	// Publish PR event
	err = nc.Publish(config.InputSubject, prJSON)
	require.NoError(t, err)

	// Wait for output events (should get multiple: relationships from PR)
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
			body:     "Implements docs/specs/auth.md",
			expected: []string{"docs/specs/auth.md"},
		},
		{
			name:     "Multiple spec references",
			body:     "See docs/specs/auth.md and docs/specs/storage.md",
			expected: []string{"docs/specs/auth.md", "docs/specs/storage.md"},
		},
		{
			name:     "No spec references",
			body:     "This is a simple PR",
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
			name:     "Fixes issue",
			body:     "Fixes #42",
			expected: []int{42},
		},
		{
			name:     "Closes issue",
			body:     "Closes #15",
			expected: []int{15},
		},
		{
			name:     "Implements issue",
			body:     "Implements #42",
			expected: []int{42},
		},
		{
			name:     "Multiple patterns",
			body:     "Fixes #41\nImplements #42\nCloses #15",
			expected: []int{41, 42, 15},
		},
		{
			name:     "No issue references",
			body:     "This is a simple PR",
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
			body:     "Related to discussion #15 and discussion #20",
			expected: []int{15, 20},
		},
		{
			name:     "No discussion references",
			body:     "This is a simple PR",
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

	prEntity := &entity.PREntity{
		EntityID: "org.semmem.github.prs.123",
		Type:     string(entity.TypePR),
		Number:   123,
		Title:    "Implement JWT authentication",
		Body:     "Implements docs/specs/auth.md\nFixes #41\nImplements #42\nSee discussion #15",
	}

	relationships := processor.createRelationships(prEntity)

	// Should have 4 relationships: spec, 2 issues, discussion
	assert.Len(t, relationships, 4)

	// Check spec relationship
	specRel := findRelationship(relationships, "org.semmem.specs.auth.md")
	require.NotNil(t, specRel, "Should have spec relationship")
	assert.Equal(t, "implements", specRel.Predicate)

	// Check issue relationships
	issue41Rel := findRelationship(relationships, "org.semmem.github.issues.41")
	require.NotNil(t, issue41Rel, "Should have issue 41 relationship")
	assert.Equal(t, "fixes", issue41Rel.Predicate)

	issue42Rel := findRelationship(relationships, "org.semmem.github.issues.42")
	require.NotNil(t, issue42Rel, "Should have issue 42 relationship")
	assert.Equal(t, "implements", issue42Rel.Predicate)

	// Check discussion relationship
	discussionRel := findRelationship(relationships, "org.semmem.github.discussions.15")
	require.NotNil(t, discussionRel, "Should have discussion relationship")
	assert.Equal(t, "references", discussionRel.Predicate)
}

func TestProcessor_ExtractReviews(t *testing.T) {
	processor := &Processor{}

	// Load PR with reviews
	githubPR := githubtest.LoadPRFixture(t, "pr_with_reviews.json")

	// Convert to entity
	prEntity := convertGitHubPRToEntity(githubPR)

	// Convert to processor's PR type for extracting reviews
	processorPR := convertToProcessorPR(githubPR)
	reviews := processor.extractReviews(processorPR, prEntity.EntityID)

	// Should have 3 reviews
	assert.Len(t, reviews, 3)

	// Check first review (changes requested)
	assert.Equal(t, "org.semmem.github.prs.123.reviews.9876543", reviews[0].EntityID)
	assert.Equal(t, "reviewer1", reviews[0].Author)
	assert.Equal(t, "CHANGES_REQUESTED", reviews[0].State)

	// Check second review (approved)
	assert.Equal(t, "org.semmem.github.prs.123.reviews.9876544", reviews[1].EntityID)
	assert.Equal(t, "reviewer2", reviews[1].Author)
	assert.Equal(t, "APPROVED", reviews[1].State)

	// Check third review (approved)
	assert.Equal(t, "org.semmem.github.prs.123.reviews.9876545", reviews[2].EntityID)
	assert.Equal(t, "reviewer1", reviews[2].Author)
	assert.Equal(t, "APPROVED", reviews[2].State)
}

func TestProcessor_CreateReviewRelationships(t *testing.T) {
	processor := &Processor{}

	prEntity := &entity.PREntity{
		EntityID: "org.semmem.github.prs.123",
		Number:   123,
	}

	reviewEntity := &entity.PRReviewEntity{
		EntityID: "org.semmem.github.prs.123.reviews.1",
		ParentPR: "org.semmem.github.prs.123",
		Author:   "reviewer1",
		State:    "APPROVED",
	}

	rel := processor.createReviewRelationship(prEntity, reviewEntity)

	require.NotNil(t, rel)
	assert.Equal(t, prEntity.EntityID, rel.Subject)
	assert.Equal(t, "reviewed_by", rel.Predicate)
	assert.Equal(t, reviewEntity.EntityID, rel.Object)
}

func TestProcessor_CreateApprovalRelationship(t *testing.T) {
	processor := &Processor{}

	prEntity := &entity.PREntity{
		EntityID: "org.semmem.github.prs.123",
		Number:   123,
	}

	// Approved review
	approvedReview := &entity.PRReviewEntity{
		EntityID: "org.semmem.github.prs.123.reviews.1",
		Author:   "reviewer1",
		State:    "APPROVED",
	}

	approvalRel := processor.createApprovalRelationship(prEntity, approvedReview)
	require.NotNil(t, approvalRel)
	assert.Equal(t, prEntity.EntityID, approvalRel.Subject)
	assert.Equal(t, "approved_by", approvalRel.Predicate)
	assert.Contains(t, approvalRel.Object, "reviewer1")

	// Non-approved review
	changesReview := &entity.PRReviewEntity{
		EntityID: "org.semmem.github.prs.123.reviews.2",
		Author:   "reviewer2",
		State:    "CHANGES_REQUESTED",
	}

	noApprovalRel := processor.createApprovalRelationship(prEntity, changesReview)
	assert.Nil(t, noApprovalRel, "Should not create approval for non-approved review")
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

func convertGitHubPRToEntity(pr *githubtest.PullRequest) *entity.PREntity {
	createdAt, _ := time.Parse(time.RFC3339, pr.CreatedAt)
	updatedAt, _ := time.Parse(time.RFC3339, pr.UpdatedAt)

	prEntity := &entity.PREntity{
		EntityID:     "org.semmem.github.prs.123",
		Type:         string(entity.TypePR),
		Number:       pr.Number,
		Title:        pr.Title,
		State:        pr.State,
		IsDraft:      pr.Draft,
		Author:       pr.User.Login,
		CreatedAt:    createdAt.Unix(),
		UpdatedAt:    updatedAt.Unix(),
		BaseBranch:   pr.Base.Ref,
		HeadBranch:   pr.Head.Ref,
		Additions:    pr.Additions,
		Deletions:    pr.Deletions,
		FilesChanged: pr.ChangedFiles,
		Body:         pr.Body,
		ExternalURL:  pr.HTMLURL,
	}

	// Handle merged state
	if pr.MergedAt != nil && *pr.MergedAt != "" {
		mergedAt, _ := time.Parse(time.RFC3339, *pr.MergedAt)
		prEntity.MergedAt = mergedAt.Unix()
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

	// Count approvals
	approvalCount := 0
	for _, review := range pr.Reviews {
		if review.State == "APPROVED" {
			approvalCount++
		}
	}
	prEntity.ApprovalCount = approvalCount

	return prEntity
}

func convertToProcessorPR(githubPR *githubtest.PullRequest) *GitHubPullRequest {
	processorPR := &GitHubPullRequest{
		Reviews: make([]GitHubPRReview, 0, len(githubPR.Reviews)),
	}

	for _, review := range githubPR.Reviews {
		processorReview := GitHubPRReview{
			ID:          review.ID,
			Body:        review.Body,
			State:       review.State,
			SubmittedAt: review.SubmittedAt,
			HTMLURL:     review.HTMLURL,
		}
		processorReview.User.Login = review.User.Login
		processorPR.Reviews = append(processorPR.Reviews, processorReview)
	}

	return processorPR
}

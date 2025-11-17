package entity

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIssueEntity_ToEntityState(t *testing.T) {
	issue := &IssueEntity{
		EntityID:    "org.semmem.github.issues.42",
		Type:        string(TypeIssue),
		Number:      42,
		Title:       "Add authentication",
		State:       "open",
		Author:      "testuser",
		Assignees:   []string{"reviewer1", "reviewer2"},
		Labels:      []string{"enhancement", "security"},
		CreatedAt:   time.Now().UnixMilli(),
		UpdatedAt:   time.Now().UnixMilli(),
		Body:        "Implements docs/specs/auth.md",
		ExternalURL: "https://github.com/test/repo/issues/42",
	}

	entityState := issue.ToEntityState()

	assert.Equal(t, issue.EntityID, entityState.Node.ID)
	assert.Equal(t, string(TypeIssue), entityState.Node.Type)
	assert.Equal(t, "semmem.entity.issue.v1", entityState.MessageType)
	assert.Equal(t, float64(42), entityState.Node.Properties["number"]) // JSON unmarshals numbers as float64
	assert.Equal(t, "Add authentication", entityState.Node.Properties["title"])
	assert.Equal(t, "open", entityState.Node.Properties["state"])
}

func TestDiscussionEntity_ToEntityState(t *testing.T) {
	discussion := &DiscussionEntity{
		EntityID:    "org.semmem.github.discussions.15",
		Type:        string(TypeDiscussion),
		Number:      15,
		Title:       "How to implement auth?",
		Category:    "Q&A",
		Author:      "asker",
		CreatedAt:   time.Now().UnixMilli(),
		UpdatedAt:   time.Now().UnixMilli(),
		Answered:    true,
		Body:        "Discussion about authentication implementation",
		ExternalURL: "https://github.com/test/repo/discussions/15",
	}

	entityState := discussion.ToEntityState()

	assert.Equal(t, discussion.EntityID, entityState.Node.ID)
	assert.Equal(t, string(TypeDiscussion), entityState.Node.Type)
	assert.Equal(t, "semmem.entity.discussion.v1", entityState.MessageType)
	assert.Equal(t, float64(15), entityState.Node.Properties["number"]) // JSON unmarshals numbers as float64
	assert.Equal(t, "Q&A", entityState.Node.Properties["category"])
	assert.True(t, entityState.Node.Properties["answered"].(bool))
}

func TestDiscussionCommentEntity_ToEntityState(t *testing.T) {
	comment := &DiscussionCommentEntity{
		EntityID:         "org.semmem.github.discussions.15.comments.abc123",
		Type:             string(TypeDiscussionComment),
		CommentID:        "abc123",
		ParentDiscussion: "org.semmem.github.discussions.15",
		Author:           "answerer",
		CreatedAt:        time.Now().UnixMilli(),
		IsAnswer:         true,
		Body:             "Here's how you implement auth...",
		ExternalURL:      "https://github.com/test/repo/discussions/15#comment-abc123",
	}

	entityState := comment.ToEntityState()

	assert.Equal(t, comment.EntityID, entityState.Node.ID)
	assert.Equal(t, string(TypeDiscussionComment), entityState.Node.Type)
	assert.Equal(t, "semmem.entity.discussion_comment.v1", entityState.MessageType)
	assert.Equal(t, "abc123", entityState.Node.Properties["comment_id"])
	assert.Equal(t, "org.semmem.github.discussions.15", entityState.Node.Properties["parent_discussion"])
	assert.True(t, entityState.Node.Properties["is_answer"].(bool))
}

func TestPREntity_ToEntityState(t *testing.T) {
	pr := &PREntity{
		EntityID:      "org.semmem.github.prs.123",
		Type:          string(TypePR),
		Number:        123,
		Title:         "Implement authentication",
		State:         "merged",
		IsDraft:       false,
		Author:        "contributor",
		Reviewers:     []string{"reviewer1", "reviewer2"},
		Labels:        []string{"feature", "security"},
		CreatedAt:     time.Now().Add(-7 * 24 * time.Hour).UnixMilli(),
		UpdatedAt:     time.Now().Add(-1 * time.Hour).UnixMilli(),
		MergedAt:      time.Now().UnixMilli(),
		MergedBy:      "maintainer",
		BaseBranch:    "main",
		HeadBranch:    "feature/auth",
		Additions:     245,
		Deletions:     18,
		FilesChanged:  12,
		ApprovalCount: 2,
		Body:          "Implements #42",
		ExternalURL:   "https://github.com/test/repo/pull/123",
	}

	entityState := pr.ToEntityState()

	assert.Equal(t, pr.EntityID, entityState.Node.ID)
	assert.Equal(t, string(TypePR), entityState.Node.Type)
	assert.Equal(t, "semmem.entity.pr.v1", entityState.MessageType)
	assert.Equal(t, float64(123), entityState.Node.Properties["number"]) // JSON unmarshals numbers as float64
	assert.Equal(t, "merged", entityState.Node.Properties["state"])
	assert.Equal(t, false, entityState.Node.Properties["is_draft"])
	assert.Equal(t, "maintainer", entityState.Node.Properties["merged_by"])
	assert.Equal(t, float64(245), entityState.Node.Properties["additions"])
	assert.Equal(t, float64(18), entityState.Node.Properties["deletions"])
	assert.Equal(t, float64(2), entityState.Node.Properties["approval_count"])
}

func TestPRReviewEntity_ToEntityState(t *testing.T) {
	review := &PRReviewEntity{
		EntityID:    "org.semmem.github.prs.123.reviews.rev456",
		Type:        string(TypePRReview),
		ReviewID:    "rev456",
		ParentPR:    "org.semmem.github.prs.123",
		Author:      "reviewer1",
		State:       "APPROVED",
		CreatedAt:   time.Now().UnixMilli(),
		Body:        "LGTM! Nice implementation.",
		ExternalURL: "https://github.com/test/repo/pull/123#pullrequestreview-rev456",
	}

	entityState := review.ToEntityState()

	assert.Equal(t, review.EntityID, entityState.Node.ID)
	assert.Equal(t, string(TypePRReview), entityState.Node.Type)
	assert.Equal(t, "semmem.entity.pr_review.v1", entityState.MessageType)
	assert.Equal(t, "rev456", entityState.Node.Properties["review_id"])
	assert.Equal(t, "org.semmem.github.prs.123", entityState.Node.Properties["parent_pr"])
	assert.Equal(t, "APPROVED", entityState.Node.Properties["state"])
}

func TestEntityID_Creation(t *testing.T) {
	tests := []struct {
		name     string
		domain   string
		category string
		instance string
		expected string
	}{
		{
			name:     "issue with number",
			domain:   "github",
			category: "issues",
			instance: "42",
			expected: "org.semmem.github.issues.42",
		},
		{
			name:     "discussion with number",
			domain:   "github",
			category: "discussions",
			instance: "15",
			expected: "org.semmem.github.discussions.15",
		},
		{
			name:     "discussion comment",
			domain:   "github",
			category: "discussions.15.comments",
			instance: "abc123",
			expected: "org.semmem.github.discussions.15.comments.abc123",
		},
		{
			name:     "pr with number",
			domain:   "github",
			category: "prs",
			instance: "123",
			expected: "org.semmem.github.prs.123",
		},
		{
			name:     "pr review",
			domain:   "github",
			category: "prs.123.reviews",
			instance: "rev456",
			expected: "org.semmem.github.prs.123.reviews.rev456",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := NewEntityID(tt.domain, tt.category, tt.instance)
			assert.Equal(t, tt.expected, result)

			// Verify it can be parsed back
			err := ValidateEntityID(result)
			assert.NoError(t, err)
		})
	}
}

func TestGitHubEntity_JSONSerialization(t *testing.T) {
	t.Run("IssueEntity", func(t *testing.T) {
		issue := &IssueEntity{
			EntityID:  "org.semmem.github.issues.42",
			Type:      string(TypeIssue),
			Number:    42,
			Title:     "Test Issue",
			State:     "open",
			Author:    "testuser",
			Labels:    []string{"bug", "urgent"},
			CreatedAt: time.Now().UnixMilli(),
			UpdatedAt: time.Now().UnixMilli(),
		}

		// Serialize
		data, err := json.Marshal(issue)
		require.NoError(t, err)

		// Deserialize
		var decoded IssueEntity
		err = json.Unmarshal(data, &decoded)
		require.NoError(t, err)

		assert.Equal(t, issue.EntityID, decoded.EntityID)
		assert.Equal(t, issue.Number, decoded.Number)
		assert.Equal(t, issue.Title, decoded.Title)
		assert.Equal(t, issue.Labels, decoded.Labels)
	})

	t.Run("PREntity", func(t *testing.T) {
		pr := &PREntity{
			EntityID:      "org.semmem.github.prs.123",
			Type:          string(TypePR),
			Number:        123,
			Title:         "Test PR",
			State:         "merged",
			IsDraft:       false,
			Additions:     100,
			Deletions:     50,
			FilesChanged:  5,
			ApprovalCount: 2,
		}

		// Serialize
		data, err := json.Marshal(pr)
		require.NoError(t, err)

		// Deserialize
		var decoded PREntity
		err = json.Unmarshal(data, &decoded)
		require.NoError(t, err)

		assert.Equal(t, pr.EntityID, decoded.EntityID)
		assert.Equal(t, pr.Number, decoded.Number)
		assert.Equal(t, pr.IsDraft, decoded.IsDraft)
		assert.Equal(t, pr.Additions, decoded.Additions)
		assert.Equal(t, pr.ApprovalCount, decoded.ApprovalCount)
	})
}

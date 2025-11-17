package entity

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/c360/semstreams/graph"
	"github.com/c360/semstreams/message"
)

// Type represents the type of SemMem entity
type Type string

// Entity type constants define the different types of semantic entities in the system.
const (
	TypeSpec              Type = "Spec"
	TypeDoc               Type = "Doc"
	TypeIssue             Type = "Issue"
	TypeDiscussion        Type = "Discussion"
	TypeDiscussionComment Type = "DiscussionComment"
	TypePR                Type = "PullRequest"
	TypePRReview          Type = "PRReview"
	TypeCode              Type = "Code"
	TypeDecision          Type = "Decision"
)

// SpecEntity represents a specification document.
type SpecEntity struct {
	EntityID     string   `json:"entity_id"`              // org.semmem.docs.specs.{name}
	Type         string   `json:"type"`                   // "Spec"
	Title        string   `json:"title"`                  // Document title
	Status       string   `json:"status"`                 // draft|active|deprecated
	Version      string   `json:"version,omitempty"`      // semver (e.g., "1.0.0")
	Author       string   `json:"author,omitempty"`       // Author name/email
	LastModified int64    `json:"last_modified"`          // Unix timestamp (milliseconds)
	ContentRef   string   `json:"content_ref"`            // ObjectStore key for full content
	FilePath     string   `json:"file_path"`              // Original file path
	Category     string   `json:"category,omitempty"`     // auth, storage, ui, etc
	Dependencies []string `json:"dependencies,omitempty"` // Other spec entity IDs
	Hash         string   `json:"hash,omitempty"`         // Content hash (SHA-256)
}

// DocEntity represents a documentation file.
type DocEntity struct {
	EntityID     string `json:"entity_id"`         // org.semmem.docs.{path}
	Type         string `json:"type"`              // "Doc"
	Title        string `json:"title"`             // Document title
	FilePath     string `json:"file_path"`         // Original file path
	LastModified int64  `json:"last_modified"`     // Unix timestamp (milliseconds)
	ContentRef   string `json:"content_ref"`       // ObjectStore key for full content
	Category     string `json:"category,omitempty"` // Category/section
	Hash         string `json:"hash,omitempty"`    // Content hash (SHA-256)
}

// IssueEntity represents a GitHub Issue (Phase 2).
type IssueEntity struct {
	EntityID     string   `json:"entity_id"`            // org.semmem.github.issues.{number}
	Type         string   `json:"type"`                 // "Issue"
	Number       int      `json:"number"`               // GitHub issue number
	Title        string   `json:"title"`                // Issue title
	State        string   `json:"state"`                // open|closed
	Author       string   `json:"author"`               // GitHub username
	Assignees    []string `json:"assignees,omitempty"`  // Assigned users
	Labels       []string `json:"labels,omitempty"`     // Issue labels
	CreatedAt    int64    `json:"created_at"`           // Unix timestamp
	UpdatedAt    int64    `json:"updated_at"`           // Unix timestamp
	ClosedAt     int64    `json:"closed_at,omitempty"`  // Unix timestamp (if closed)
	Body         string   `json:"body,omitempty"`       // Issue body
	ExternalURL  string   `json:"external_url"`         // GitHub URL
}

// DiscussionEntity represents a GitHub Discussion (Phase 2).
type DiscussionEntity struct {
	EntityID    string `json:"entity_id"`       // org.semmem.github.discussions.{id}
	Type        string `json:"type"`            // "Discussion"
	Number      int    `json:"number"`          // Discussion number
	Title       string `json:"title"`           // Discussion title
	Category    string `json:"category"`        // Q&A, General, Ideas, etc
	Author      string `json:"author"`          // GitHub username
	CreatedAt   int64  `json:"created_at"`      // Unix timestamp
	UpdatedAt   int64  `json:"updated_at"`      // Unix timestamp
	Answered    bool   `json:"answered"`        // Has accepted answer
	Body        string `json:"body,omitempty"`  // Discussion body
	ExternalURL string `json:"external_url"`    // GitHub URL
}

// DiscussionCommentEntity represents a comment on a GitHub Discussion (Phase 2).
type DiscussionCommentEntity struct {
	EntityID         string `json:"entity_id"`           // org.semmem.github.discussions.{id}.comments.{cid}
	Type             string `json:"type"`                // "DiscussionComment"
	CommentID        string `json:"comment_id"`          // GitHub comment ID
	ParentDiscussion string `json:"parent_discussion"`   // Parent discussion entity ID
	Author           string `json:"author"`              // GitHub username
	CreatedAt        int64  `json:"created_at"`          // Unix timestamp
	IsAnswer         bool   `json:"is_answer"`           // Marked as accepted answer
	Body             string `json:"body,omitempty"`      // Comment body
	ExternalURL      string `json:"external_url"`        // GitHub URL
}

// PREntity represents a GitHub Pull Request (Phase 2).
type PREntity struct {
	EntityID      string   `json:"entity_id"`           // org.semmem.github.prs.{number}
	Type          string   `json:"type"`                // "PullRequest"
	Number        int      `json:"number"`              // PR number
	Title         string   `json:"title"`               // PR title
	State         string   `json:"state"`               // open|closed|merged
	IsDraft       bool     `json:"is_draft"`            // Draft PR
	Author        string   `json:"author"`              // GitHub username
	Reviewers     []string `json:"reviewers,omitempty"` // Requested reviewers
	Labels        []string `json:"labels,omitempty"`    // PR labels
	CreatedAt     int64    `json:"created_at"`          // Unix timestamp
	UpdatedAt     int64    `json:"updated_at"`          // Unix timestamp
	MergedAt      int64    `json:"merged_at,omitempty"` // Unix timestamp (if merged)
	MergedBy      string   `json:"merged_by,omitempty"` // GitHub username who merged
	BaseBranch    string   `json:"base_branch"`         // Target branch
	HeadBranch    string   `json:"head_branch"`         // Source branch
	Additions     int      `json:"additions"`           // Lines added
	Deletions     int      `json:"deletions"`           // Lines deleted
	FilesChanged  int      `json:"files_changed"`       // Number of files changed
	ApprovalCount int      `json:"approval_count"`      // Number of approving reviews
	Body          string   `json:"body,omitempty"`      // PR body
	ExternalURL   string   `json:"external_url"`        // GitHub URL
}

// PRReviewEntity represents a code review on a GitHub Pull Request (Phase 2).
type PRReviewEntity struct {
	EntityID   string `json:"entity_id"`        // org.semmem.github.prs.{number}.reviews.{rid}
	Type       string `json:"type"`             // "PRReview"
	ReviewID   string `json:"review_id"`        // GitHub review ID
	ParentPR   string `json:"parent_pr"`        // Parent PR entity ID
	Author     string `json:"author"`           // GitHub username
	State      string `json:"state"`            // APPROVED|CHANGES_REQUESTED|COMMENTED|DISMISSED
	CreatedAt  int64  `json:"created_at"`       // Unix timestamp
	Body       string `json:"body,omitempty"`   // Review body
	ExternalURL string `json:"external_url"`    // GitHub URL
}

// CodeEntity represents a code element (Phase 3).
type CodeEntity struct {
	EntityID    string `json:"entity_id"`          // org.semmem.code.{package}.{name}
	Type        string `json:"type"`               // "Code"
	ElementType string `json:"element_type"`       // package|struct|interface|function
	Name        string `json:"name"`               // Element name
	Package     string `json:"package"`            // Go package path
	FilePath    string `json:"file_path"`          // Source file
	Line        int    `json:"line,omitempty"`     // Line number
	Signature   string `json:"signature,omitempty"` // Function/method signature
	DocString   string `json:"doc_string,omitempty"` // GoDoc comment
}

// DecisionEntity represents an Architectural Decision Record (Phase 4).
type DecisionEntity struct {
	EntityID     string `json:"entity_id"`             // org.semmem.decisions.{id}
	Type         string `json:"type"`                  // "Decision"
	Title        string `json:"title"`                 // Decision title
	Status       string `json:"status"`                // proposed|accepted|deprecated|superseded
	Date         int64  `json:"date"`                  // Unix timestamp
	Decision     string `json:"decision"`              // What was decided
	Rationale    string `json:"rationale"`             // Why this was decided
	Alternatives string `json:"alternatives,omitempty"` // Alternatives considered
	Consequences string `json:"consequences,omitempty"` // Expected consequences
	FilePath     string `json:"file_path"`             // ADR file path
	ContentRef   string `json:"content_ref"`           // ObjectStore key
}

// ToEntityState converts a SemMem entity to a SemStreams EntityState.
// This allows SemMem entities to be stored in the GraphProcessor.
func (e *SpecEntity) ToEntityState() *graph.EntityState {
	attributes, _ := json.Marshal(e)

	// Store full entity as JSON in properties
	var props map[string]any
	json.Unmarshal(attributes, &props)

	return &graph.EntityState{
		Node: graph.NodeProperties{
			ID:         e.EntityID,
			Type:       string(TypeSpec),
			Properties: props,
			Status:     graph.StatusActive,
		},
		Edges:       []graph.Edge{},
		Triples:     []message.Triple{},
		ObjectRef:   e.ContentRef,
		MessageType: "semmem.entity.spec.v1",
		Version:     1,
		UpdatedAt:   time.UnixMilli(e.LastModified),
	}
}

// ToEntityState converts a DocEntity to EntityState.
func (e *DocEntity) ToEntityState() *graph.EntityState {
	attributes, _ := json.Marshal(e)

	var props map[string]any
	json.Unmarshal(attributes, &props)

	return &graph.EntityState{
		Node: graph.NodeProperties{
			ID:         e.EntityID,
			Type:       string(TypeDoc),
			Properties: props,
			Status:     graph.StatusActive,
		},
		Edges:       []graph.Edge{},
		Triples:     []message.Triple{},
		ObjectRef:   e.ContentRef,
		MessageType: "semmem.entity.doc.v1",
		Version:     1,
		UpdatedAt:   time.UnixMilli(e.LastModified),
	}
}

// ToEntityState converts an IssueEntity to EntityState.
func (e *IssueEntity) ToEntityState() *graph.EntityState {
	attributes, _ := json.Marshal(e)

	var props map[string]any
	json.Unmarshal(attributes, &props)

	return &graph.EntityState{
		Node: graph.NodeProperties{
			ID:         e.EntityID,
			Type:       string(TypeIssue),
			Properties: props,
			Status:     graph.StatusActive,
		},
		Edges:       []graph.Edge{},
		Triples:     []message.Triple{},
		MessageType: "semmem.entity.issue.v1",
		Version:     1,
		UpdatedAt:   time.UnixMilli(e.UpdatedAt),
	}
}

// ToEntityState converts a DiscussionEntity to EntityState.
func (e *DiscussionEntity) ToEntityState() *graph.EntityState {
	attributes, _ := json.Marshal(e)

	var props map[string]any
	json.Unmarshal(attributes, &props)

	return &graph.EntityState{
		Node: graph.NodeProperties{
			ID:         e.EntityID,
			Type:       string(TypeDiscussion),
			Properties: props,
			Status:     graph.StatusActive,
		},
		Edges:       []graph.Edge{},
		Triples:     []message.Triple{},
		MessageType: "semmem.entity.discussion.v1",
		Version:     1,
		UpdatedAt:   time.UnixMilli(e.UpdatedAt),
	}
}

// ToEntityState converts a DiscussionCommentEntity to EntityState.
func (e *DiscussionCommentEntity) ToEntityState() *graph.EntityState {
	attributes, _ := json.Marshal(e)

	var props map[string]any
	json.Unmarshal(attributes, &props)

	return &graph.EntityState{
		Node: graph.NodeProperties{
			ID:         e.EntityID,
			Type:       string(TypeDiscussionComment),
			Properties: props,
			Status:     graph.StatusActive,
		},
		Edges:       []graph.Edge{},
		Triples:     []message.Triple{},
		MessageType: "semmem.entity.discussion_comment.v1",
		Version:     1,
		UpdatedAt:   time.UnixMilli(e.CreatedAt),
	}
}

// ToEntityState converts a PREntity to EntityState.
func (e *PREntity) ToEntityState() *graph.EntityState {
	attributes, _ := json.Marshal(e)

	var props map[string]any
	json.Unmarshal(attributes, &props)

	return &graph.EntityState{
		Node: graph.NodeProperties{
			ID:         e.EntityID,
			Type:       string(TypePR),
			Properties: props,
			Status:     graph.StatusActive,
		},
		Edges:       []graph.Edge{},
		Triples:     []message.Triple{},
		MessageType: "semmem.entity.pr.v1",
		Version:     1,
		UpdatedAt:   time.UnixMilli(e.UpdatedAt),
	}
}

// ToEntityState converts a PRReviewEntity to EntityState.
func (e *PRReviewEntity) ToEntityState() *graph.EntityState {
	attributes, _ := json.Marshal(e)

	var props map[string]any
	json.Unmarshal(attributes, &props)

	return &graph.EntityState{
		Node: graph.NodeProperties{
			ID:         e.EntityID,
			Type:       string(TypePRReview),
			Properties: props,
			Status:     graph.StatusActive,
		},
		Edges:       []graph.Edge{},
		Triples:     []message.Triple{},
		MessageType: "semmem.entity.pr_review.v1",
		Version:     1,
		UpdatedAt:   time.UnixMilli(e.CreatedAt),
	}
}

// ToEntityState converts a CodeEntity to EntityState.
func (e *CodeEntity) ToEntityState() *graph.EntityState {
	attributes, _ := json.Marshal(e)

	var props map[string]any
	json.Unmarshal(attributes, &props)

	return &graph.EntityState{
		Node: graph.NodeProperties{
			ID:         e.EntityID,
			Type:       string(TypeCode),
			Properties: props,
			Status:     graph.StatusActive,
		},
		Edges:       []graph.Edge{},
		Triples:     []message.Triple{},
		MessageType: "semmem.entity.code.v1",
		Version:     1,
		UpdatedAt:   time.Now(),
	}
}

// ToEntityState converts a DecisionEntity to EntityState.
func (e *DecisionEntity) ToEntityState() *graph.EntityState {
	attributes, _ := json.Marshal(e)

	var props map[string]any
	json.Unmarshal(attributes, &props)

	return &graph.EntityState{
		Node: graph.NodeProperties{
			ID:         e.EntityID,
			Type:       string(TypeDecision),
			Properties: props,
			Status:     graph.StatusActive,
		},
		Edges:       []graph.Edge{},
		Triples:     []message.Triple{},
		ObjectRef:   e.ContentRef,
		MessageType: "semmem.entity.decision.v1",
		Version:     1,
		UpdatedAt:   time.UnixMilli(e.Date),
	}
}

// NewEntityID creates a hierarchical entity ID following the pattern:
// org.semmem.{domain}.{category}.{instance}
//
// Examples:
//   - org.semmem.docs.specs.auth-spec
//   - org.semmem.docs.api-guide
//   - org.semmem.github.issues.42
//   - org.semmem.code.natsclient.Client
func NewEntityID(domain, category, instance string) string {
	parts := []string{"org", "semmem", domain}
	if category != "" {
		parts = append(parts, category)
	}
	parts = append(parts, instance)

	return strings.Join(parts, ".")
}

// ParseEntityID parses an entity ID into its components.
// Returns: domain, category, instance, error
//
// Example: "org.semmem.docs.specs.auth" -> "docs", "specs", "auth", nil
func ParseEntityID(entityID string) (domain, category, instance string, err error) {
	parts := strings.Split(entityID, ".")

	// Must have at least org.semmem.domain.instance (4 parts)
	if len(parts) < 4 {
		return "", "", "", fmt.Errorf("invalid entity ID format: %s (expected org.semmem.{domain}.{category?}.{instance})", entityID)
	}

	// Verify prefix
	if parts[0] != "org" || parts[1] != "semmem" {
		return "", "", "", fmt.Errorf("invalid entity ID prefix: %s (expected org.semmem)", entityID)
	}

	domain = parts[2]

	// If 4 parts: org.semmem.domain.instance (no category)
	if len(parts) == 4 {
		return domain, "", parts[3], nil
	}

	// If 5+ parts: org.semmem.domain.category.instance...
	category = parts[3]
	instance = strings.Join(parts[4:], ".")

	return domain, category, instance, nil
}

// ValidateEntityID checks if an entity ID is well-formed.
func ValidateEntityID(entityID string) error {
	_, _, _, err := ParseEntityID(entityID)
	return err
}

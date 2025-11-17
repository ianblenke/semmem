package github

import "context"

// Client is the unified interface for GitHub API operations.
//
// It supports both READ operations (syncing data into SemMem) and
// WRITE operations (creating/updating issues from spec-kit tasks).
//
// The interface provides:
//   - Shared rate limiting across all operations (5000 req/hr)
//   - Single authentication token management
//   - Consistent error handling and retry logic
//   - Mock-able for testing
type Client interface {
	// ========================================
	// READ Operations (Syncing GitHub → SemMem)
	// ========================================

	// ListIssues lists issues in the repository
	ListIssues(ctx context.Context, opts ListOptions) ([]*Issue, error)

	// GetIssue retrieves a single issue by number
	// Returns nil if issue doesn't exist (not an error)
	GetIssue(ctx context.Context, number int) (*Issue, error)

	// ListPullRequests lists pull requests in the repository
	ListPullRequests(ctx context.Context, opts ListOptions) ([]*PullRequest, error)

	// GetPullRequest retrieves a single PR by number
	GetPullRequest(ctx context.Context, number int) (*PullRequest, error)

	// ListDiscussions lists discussions in the repository (GraphQL)
	ListDiscussions(ctx context.Context, opts ListOptions) ([]*Discussion, error)

	// GetDiscussion retrieves a single discussion by number (GraphQL)
	GetDiscussion(ctx context.Context, number int) (*Discussion, error)

	// ========================================
	// WRITE Operations (Spec-Kit Tasks → GitHub)
	// ========================================

	// CreateIssue creates a new issue
	// Used by TaskProcessor to create issues from spec-kit tasks
	CreateIssue(ctx context.Context, req CreateIssueRequest) (*Issue, error)

	// UpdateIssue updates an existing issue
	// Used to sync changes from spec-kit to GitHub
	UpdateIssue(ctx context.Context, number int, req UpdateIssueRequest) (*Issue, error)

	// CloseIssue closes an issue
	// Used when task is marked complete in spec-kit
	CloseIssue(ctx context.Context, number int) error

	// AddIssueComment adds a comment to an existing issue
	// Used to add context or status updates
	AddIssueComment(ctx context.Context, number int, body string) error

	// ========================================
	// Rate Limiting & Metadata
	// ========================================

	// GetRateLimit retrieves current rate limit status
	// Shared across all operations (5000 req/hr for authenticated)
	GetRateLimit(ctx context.Context) (*RateLimit, error)

	// WaitForRateLimit blocks until rate limit allows request
	// Returns error if context cancelled
	WaitForRateLimit(ctx context.Context) error
}

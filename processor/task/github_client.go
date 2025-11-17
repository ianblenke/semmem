package task

import "context"

// GitHubIssue represents a GitHub issue (subset of fields we care about)
type GitHubIssue struct {
	Number   int      `json:"number"`
	Title    string   `json:"title"`
	Body     string   `json:"body"`
	State    string   `json:"state"`    // "open", "closed"
	Labels   []string `json:"labels"`   // Label names
	Assignee string   `json:"assignee"` // Username
	URL      string   `json:"html_url"` // Full GitHub URL
}

// CreateIssueRequest represents a request to create a GitHub issue
type CreateIssueRequest struct {
	Title    string   `json:"title"`
	Body     string   `json:"body"`
	Labels   []string `json:"labels,omitempty"`
	Assignee string   `json:"assignee,omitempty"`
}

// GitHubClient is the interface for interacting with GitHub API
//
// This interface allows us to:
//   - Use mock implementation for unit tests
//   - Swap in real GitHub API client when test repo is ready
//   - Test TaskProcessor logic without hitting real API
type GitHubClient interface {
	// CreateIssue creates a new GitHub issue
	// Returns the created issue or an error
	CreateIssue(ctx context.Context, req CreateIssueRequest) (*GitHubIssue, error)

	// GetIssue retrieves an existing issue by number
	// Returns nil if issue doesn't exist (not an error)
	GetIssue(ctx context.Context, number int) (*GitHubIssue, error)

	// UpdateIssue updates an existing issue
	// Used for syncing changes from spec-kit to GitHub
	UpdateIssue(ctx context.Context, number int, req CreateIssueRequest) (*GitHubIssue, error)

	// CloseIssue closes an issue (when task is marked complete)
	CloseIssue(ctx context.Context, number int) error

	// ListIssues lists issues with optional filters
	// Used for finding existing issues by labels/title
	ListIssues(ctx context.Context, filters map[string]string) ([]*GitHubIssue, error)
}

package github

import "time"

// Issue represents a GitHub issue (unified across READ and WRITE operations)
type Issue struct {
	Number    int       `json:"number"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	State     string    `json:"state"` // "open", "closed"
	Labels    []Label   `json:"labels"`
	Assignees []User    `json:"assignees"`
	Author    User      `json:"user"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	ClosedAt  *time.Time `json:"closed_at,omitempty"`
	URL       string    `json:"html_url"`
	APIURL    string    `json:"url"`
}

// PullRequest represents a GitHub pull request
type PullRequest struct {
	Number      int        `json:"number"`
	Title       string     `json:"title"`
	Body        string     `json:"body"`
	State       string     `json:"state"` // "open", "closed"
	IsDraft     bool       `json:"draft"`
	Labels      []Label    `json:"labels"`
	Author      User       `json:"user"`
	BaseBranch  string     `json:"base_ref"`
	HeadBranch  string     `json:"head_ref"`
	Additions   int        `json:"additions"`
	Deletions   int        `json:"deletions"`
	FilesChanged int       `json:"changed_files"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	MergedAt    *time.Time `json:"merged_at,omitempty"`
	MergedBy    *User      `json:"merged_by,omitempty"`
	URL         string     `json:"html_url"`
}

// Discussion represents a GitHub discussion
type Discussion struct {
	Number    int                `json:"number"`
	Title     string             `json:"title"`
	Body      string             `json:"body"`
	Category  DiscussionCategory `json:"category"`
	Answered  bool               `json:"isAnswered"`
	Answer    *DiscussionComment `json:"answer,omitempty"`
	Author    User               `json:"author"`
	Comments  []DiscussionComment `json:"comments"`
	CreatedAt time.Time          `json:"createdAt"`
	UpdatedAt time.Time          `json:"updatedAt"`
	URL       string             `json:"url"`
}

// DiscussionCategory represents a discussion category
type DiscussionCategory struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// DiscussionComment represents a comment on a discussion
type DiscussionComment struct {
	ID        string    `json:"id"`
	Body      string    `json:"body"`
	Author    User      `json:"author"`
	IsAnswer  bool      `json:"isAnswer"`
	CreatedAt time.Time `json:"createdAt"`
	URL       string    `json:"url"`
}

// User represents a GitHub user
type User struct {
	Login string `json:"login"`
	ID    int    `json:"id"`
	URL   string `json:"html_url"`
}

// Label represents a GitHub label
type Label struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

// RateLimit represents GitHub API rate limit information
type RateLimit struct {
	Limit     int       `json:"limit"`     // Max requests per hour
	Remaining int       `json:"remaining"` // Remaining requests
	Reset     time.Time `json:"reset"`     // When limit resets
	Used      int       `json:"used"`      // Requests used
}

// ListOptions represents common listing options
type ListOptions struct {
	Page    int    `json:"page"`
	PerPage int    `json:"per_page"`
	Since   string `json:"since,omitempty"` // ISO 8601 timestamp
	State   string `json:"state,omitempty"` // "open", "closed", "all"
	Labels  string `json:"labels,omitempty"` // Comma-separated labels
}

// CreateIssueRequest represents a request to create an issue
type CreateIssueRequest struct {
	Title     string   `json:"title"`
	Body      string   `json:"body,omitempty"`
	Labels    []string `json:"labels,omitempty"`
	Assignees []string `json:"assignees,omitempty"`
}

// UpdateIssueRequest represents a request to update an issue
type UpdateIssueRequest struct {
	Title     *string  `json:"title,omitempty"`
	Body      *string  `json:"body,omitempty"`
	State     *string  `json:"state,omitempty"` // "open", "closed"
	Labels    []string `json:"labels,omitempty"`
	Assignees []string `json:"assignees,omitempty"`
}

// ErrorResponse represents a GitHub API error
type ErrorResponse struct {
	Message string `json:"message"`
	Errors  []struct {
		Resource string `json:"resource"`
		Field    string `json:"field"`
		Code     string `json:"code"`
	} `json:"errors,omitempty"`
}

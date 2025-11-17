// Package github provides test fixtures and utilities for GitHub-related tests.
// Includes sample GitHub API responses (issues, PRs, discussions) and helper
// functions for loading fixture data from JSON files.
package github

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// FixturePath returns the absolute path to a GitHub fixture file given a relative path.
func FixturePath(relativePath string) string {
	// Get the path to this file
	_, filename, _, _ := runtime.Caller(0)
	// Directory containing this file
	testDir := filepath.Dir(filename)
	// Go up to semmem root, then to fixtures
	return filepath.Join(testDir, "..", "fixtures", "github", relativePath)
}

// LoadFixture loads a GitHub fixture file and returns its raw bytes for testing.
func LoadFixture(t *testing.T, relativePath string) []byte {
	t.Helper()

	path := FixturePath(relativePath)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to load fixture %s: %v", path, err)
	}

	return data
}

// LoadFixtureJSON loads a GitHub fixture file and unmarshals it into the provided interface for testing.
func LoadFixtureJSON(t *testing.T, relativePath string, v interface{}) {
	t.Helper()

	data := LoadFixture(t, relativePath)
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatalf("failed to unmarshal fixture %s: %v", relativePath, err)
	}
}

// Issue represents a GitHub issue from the REST API
type Issue struct {
	Number    int    `json:"number"`
	Title     string `json:"title"`
	State     string `json:"state"`
	User      struct {
		Login string `json:"login"`
		ID    int    `json:"id"`
	} `json:"user"`
	Labels []struct {
		Name  string `json:"name"`
		Color string `json:"color"`
	} `json:"labels"`
	Assignees []struct {
		Login string `json:"login"`
		ID    int    `json:"id"`
	} `json:"assignees"`
	Body       string  `json:"body"`
	CreatedAt  string  `json:"created_at"`
	UpdatedAt  string  `json:"updated_at"`
	ClosedAt   *string `json:"closed_at"`
	HTMLURL    string  `json:"html_url"`
}

// Discussion represents a GitHub discussion from the GraphQL API
type Discussion struct {
	ID     string `json:"id"`
	Number int    `json:"number"`
	Title  string `json:"title"`
	Body   string `json:"body"`
	Category struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	} `json:"category"`
	Author struct {
		Login string `json:"login"`
	} `json:"author"`
	IsAnswered bool `json:"isAnswered"`
	Answer     *struct {
		ID        string `json:"id"`
		CreatedAt string `json:"createdAt"`
		IsAnswer  bool   `json:"isAnswer"`
	} `json:"answer"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
	URL       string `json:"url"`
	Comments  struct {
		Nodes []DiscussionComment `json:"nodes"`
	} `json:"comments"`
}

// DiscussionComment represents a comment on a GitHub discussion
type DiscussionComment struct {
	ID   string `json:"id"`
	Body string `json:"body"`
	Author struct {
		Login string `json:"login"`
	} `json:"author"`
	CreatedAt string `json:"createdAt"`
	IsAnswer  bool   `json:"isAnswer"`
	URL       string `json:"url"`
}

// PullRequest represents a GitHub pull request from the REST API
type PullRequest struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	State  string `json:"state"`
	Draft  bool   `json:"draft"`
	User   struct {
		Login string `json:"login"`
		ID    int    `json:"id"`
	} `json:"user"`
	Labels []struct {
		Name  string `json:"name"`
		Color string `json:"color"`
	} `json:"labels"`
	Body      string  `json:"body"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
	MergedAt  *string `json:"merged_at"`
	MergedBy  *struct {
		Login string `json:"login"`
	} `json:"merged_by"`
	Base struct {
		Ref string `json:"ref"`
		SHA string `json:"sha"`
	} `json:"base"`
	Head struct {
		Ref string `json:"ref"`
		SHA string `json:"sha"`
	} `json:"head"`
	Additions     int    `json:"additions"`
	Deletions     int    `json:"deletions"`
	ChangedFiles  int    `json:"changed_files"`
	HTMLURL       string `json:"html_url"`
	Reviews       []PRReview `json:"reviews"`
	ClosingIssuesReferences *struct {
		Nodes []struct {
			Number int    `json:"number"`
			Title  string `json:"title"`
		} `json:"nodes"`
	} `json:"closingIssuesReferences"`
}

// PRReview represents a code review on a pull request
type PRReview struct {
	ID    int    `json:"id"`
	User  struct {
		Login string `json:"login"`
	} `json:"user"`
	Body        string `json:"body"`
	State       string `json:"state"` // APPROVED, CHANGES_REQUESTED, COMMENTED, DISMISSED
	SubmittedAt string `json:"submitted_at"`
	HTMLURL     string `json:"html_url"`
}

// LoadIssueFixture loads a GitHub issue fixture file and returns a parsed Issue for testing.
func LoadIssueFixture(t *testing.T, relativePath string) *Issue {
	t.Helper()

	var issue Issue
	LoadFixtureJSON(t, relativePath, &issue)
	return &issue
}

// LoadDiscussionFixture loads a GitHub discussion fixture file and returns a parsed Discussion for testing.
func LoadDiscussionFixture(t *testing.T, relativePath string) *Discussion {
	t.Helper()

	var discussion Discussion
	LoadFixtureJSON(t, relativePath, &discussion)
	return &discussion
}

// LoadPRFixture loads a GitHub pull request fixture file and returns a parsed PullRequest for testing.
func LoadPRFixture(t *testing.T, relativePath string) *PullRequest {
	t.Helper()

	var pr PullRequest
	LoadFixtureJSON(t, relativePath, &pr)
	return &pr
}

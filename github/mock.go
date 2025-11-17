package github

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// MockClient is a mock implementation of the GitHub Client interface.
//
// It allows tests to control GitHub API behavior without making real API calls.
// Each method can be configured with custom behavior via OnXxx functions.
type MockClient struct {
	mu sync.RWMutex

	// Storage for mocked data
	issues      map[int]*Issue
	prs         map[int]*PullRequest
	discussions map[int]*Discussion

	// Counters for verification
	createIssueCalls      int
	updateIssueCalls      int
	closeIssueCalls       int
	addCommentCalls       int
	listIssuesCalls       int
	listPullRequestsCalls int
	rateLimitCalls        int

	// Configurable behaviors
	onCreateIssue      func(CreateIssueRequest) (*Issue, error)
	onUpdateIssue      func(int, UpdateIssueRequest) (*Issue, error)
	onCloseIssue       func(int) error
	onAddIssueComment  func(int, string) error
	onListIssues       func(ListOptions) ([]*Issue, error)
	onGetIssue         func(int) (*Issue, error)
	onListPullRequests func(ListOptions) ([]*PullRequest, error)
	onGetPullRequest   func(int) (*PullRequest, error)
	onListDiscussions  func(ListOptions) ([]*Discussion, error)
	onGetDiscussion    func(int) (*Discussion, error)

	// Rate limit simulation
	rateLimit *RateLimit
}

// NewMockClient creates a new mock GitHub client
func NewMockClient() *MockClient {
	return &MockClient{
		issues:      make(map[int]*Issue),
		prs:         make(map[int]*PullRequest),
		discussions: make(map[int]*Discussion),
		rateLimit: &RateLimit{
			Limit:     5000,
			Remaining: 5000,
			Reset:     time.Now().Add(1 * time.Hour),
			Used:      0,
		},
	}
}

// ========================================
// Configuration Methods (for tests)
// ========================================

// OnCreateIssue configures behavior for CreateIssue
func (m *MockClient) OnCreateIssue(fn func(CreateIssueRequest) (*Issue, error)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onCreateIssue = fn
}

// OnUpdateIssue configures behavior for UpdateIssue
func (m *MockClient) OnUpdateIssue(fn func(int, UpdateIssueRequest) (*Issue, error)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onUpdateIssue = fn
}

// OnCloseIssue configures behavior for CloseIssue
func (m *MockClient) OnCloseIssue(fn func(int) error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onCloseIssue = fn
}

// OnListIssues configures behavior for ListIssues
func (m *MockClient) OnListIssues(fn func(ListOptions) ([]*Issue, error)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onListIssues = fn
}

// OnGetIssue configures behavior for GetIssue
func (m *MockClient) OnGetIssue(fn func(int) (*Issue, error)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onGetIssue = fn
}

// ========================================
// Helper Methods (for tests)
// ========================================

// AddIssue adds a mock issue to storage
func (m *MockClient) AddIssue(issue *Issue) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.issues[issue.Number] = issue
}

// GetCreateIssueCallCount returns number of CreateIssue calls
func (m *MockClient) GetCreateIssueCallCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.createIssueCalls
}

// GetUpdateIssueCallCount returns number of UpdateIssue calls
func (m *MockClient) GetUpdateIssueCallCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.updateIssueCalls
}

// GetCloseIssueCallCount returns number of CloseIssue calls
func (m *MockClient) GetCloseIssueCallCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.closeIssueCalls
}

// GetAddCommentCallCount returns number of AddIssueComment calls
func (m *MockClient) GetAddCommentCallCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.addCommentCalls
}

// GetListIssuesCallCount returns number of ListIssues calls
func (m *MockClient) GetListIssuesCallCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.listIssuesCalls
}

// SetIssue sets a mock issue for testing
func (m *MockClient) SetIssue(number int, issue *Issue) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.issues[number] = issue
}

// AddPR adds a mock pull request to storage
func (m *MockClient) AddPR(pr *PullRequest) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.prs[pr.Number] = pr
}

// SetPR sets a mock PR for testing
func (m *MockClient) SetPR(number int, pr *PullRequest) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.prs[number] = pr
}

// OnListPullRequests configures the behavior for ListPullRequests
func (m *MockClient) OnListPullRequests(fn func(ListOptions) ([]*PullRequest, error)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onListPullRequests = fn
}

// GetListPullRequestsCallCount returns number of ListPullRequests calls
func (m *MockClient) GetListPullRequestsCallCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.listPullRequestsCalls
}

// ListPullRequestsCallCount is an alias for GetListPullRequestsCallCount for test convenience
func (m *MockClient) ListPullRequestsCallCount() int {
	return m.GetListPullRequestsCallCount()
}

// Reset clears all state and counters
func (m *MockClient) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.issues = make(map[int]*Issue)
	m.prs = make(map[int]*PullRequest)
	m.discussions = make(map[int]*Discussion)
	m.createIssueCalls = 0
	m.updateIssueCalls = 0
	m.closeIssueCalls = 0
	m.addCommentCalls = 0
	m.listIssuesCalls = 0
	m.listPullRequestsCalls = 0
	m.rateLimitCalls = 0
	m.rateLimit.Remaining = m.rateLimit.Limit
	m.rateLimit.Used = 0
}

// ========================================
// Client Interface Implementation
// ========================================

// CreateIssue creates a mock issue
func (m *MockClient) CreateIssue(_ context.Context, req CreateIssueRequest) (*Issue, error) {
	m.mu.Lock()
	m.createIssueCalls++
	m.decrementRateLimit()
	fn := m.onCreateIssue
	m.mu.Unlock()

	if fn != nil {
		return fn(req)
	}

	// Default behavior: create issue with incrementing number
	m.mu.Lock()
	defer m.mu.Unlock()
	number := len(m.issues) + 1

	labels := make([]Label, len(req.Labels))
	for i, name := range req.Labels {
		labels[i] = Label{Name: name}
	}

	issue := &Issue{
		Number:    number,
		Title:     req.Title,
		Body:      req.Body,
		State:     "open",
		Labels:    labels,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		URL:       fmt.Sprintf("https://github.com/test/repo/issues/%d", number),
	}
	m.issues[number] = issue
	return issue, nil
}

// UpdateIssue updates a mock issue
func (m *MockClient) UpdateIssue(_ context.Context, number int, req UpdateIssueRequest) (*Issue, error) {
	m.mu.Lock()
	m.updateIssueCalls++
	m.decrementRateLimit()
	fn := m.onUpdateIssue
	m.mu.Unlock()

	if fn != nil {
		return fn(number, req)
	}

	// Default behavior: update existing issue
	m.mu.Lock()
	defer m.mu.Unlock()

	issue, exists := m.issues[number]
	if !exists {
		return nil, fmt.Errorf("issue %d not found", number)
	}

	if req.Title != nil {
		issue.Title = *req.Title
	}
	if req.Body != nil {
		issue.Body = *req.Body
	}
	if req.State != nil {
		issue.State = *req.State
	}
	issue.UpdatedAt = time.Now()

	return issue, nil
}

// CloseIssue closes a mock issue
func (m *MockClient) CloseIssue(_ context.Context, number int) error {
	m.mu.Lock()
	m.closeIssueCalls++
	m.decrementRateLimit()
	fn := m.onCloseIssue
	m.mu.Unlock()

	if fn != nil {
		return fn(number)
	}

	// Default behavior: mark issue as closed
	m.mu.Lock()
	defer m.mu.Unlock()

	issue, exists := m.issues[number]
	if !exists {
		return fmt.Errorf("issue %d not found", number)
	}

	issue.State = "closed"
	now := time.Now()
	issue.ClosedAt = &now
	issue.UpdatedAt = now

	return nil
}

// AddIssueComment adds a comment to a mock issue
func (m *MockClient) AddIssueComment(_ context.Context, number int, body string) error {
	m.mu.Lock()
	m.addCommentCalls++
	m.decrementRateLimit()
	fn := m.onAddIssueComment
	m.mu.Unlock()

	if fn != nil {
		return fn(number, body)
	}

	// Default behavior: verify issue exists (comments not stored in mock)
	m.mu.RLock()
	defer m.mu.RUnlock()

	_, exists := m.issues[number]
	if !exists {
		return fmt.Errorf("issue %d not found", number)
	}

	return nil
}

// GetIssue retrieves a mock issue
func (m *MockClient) GetIssue(_ context.Context, number int) (*Issue, error) {
	m.mu.Lock()
	m.decrementRateLimit()
	fn := m.onGetIssue
	m.mu.Unlock()

	if fn != nil {
		return fn(number)
	}

	m.mu.RLock()
	defer m.mu.RUnlock()
	issue, exists := m.issues[number]
	if !exists {
		return nil, nil // Not found (not an error)
	}
	return issue, nil
}

// ListIssues lists mock issues
func (m *MockClient) ListIssues(_ context.Context, opts ListOptions) ([]*Issue, error) {
	m.mu.Lock()
	m.listIssuesCalls++
	m.decrementRateLimit()
	fn := m.onListIssues
	m.mu.Unlock()

	if fn != nil {
		return fn(opts)
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	issues := make([]*Issue, 0, len(m.issues))
	for _, issue := range m.issues {
		// Apply state filter
		if opts.State != "" && opts.State != "all" && issue.State != opts.State {
			continue
		}
		issues = append(issues, issue)
	}
	return issues, nil
}

// GetRateLimit returns mock rate limit info
func (m *MockClient) GetRateLimit(_ context.Context) (*RateLimit, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rateLimitCalls++
	return m.rateLimit, nil
}

// WaitForRateLimit simulates waiting for rate limit
func (m *MockClient) WaitForRateLimit(ctx context.Context) error {
	// Mock implementation: no actual waiting
	return ctx.Err()
}

// Unimplemented methods (PRs, Discussions) - return empty for now

// ListPullRequests returns all mock pull requests, optionally filtered by the provided options.
func (m *MockClient) ListPullRequests(_ context.Context, opts ListOptions) ([]*PullRequest, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.listPullRequestsCalls++
	m.decrementRateLimit()

	if m.onListPullRequests != nil {
		return m.onListPullRequests(opts)
	}

	prs := make([]*PullRequest, 0, len(m.prs))
	for _, pr := range m.prs {
		prs = append(prs, pr)
	}
	return prs, nil
}

// GetPullRequest retrieves a mock pull request by number, returning nil if not found.
func (m *MockClient) GetPullRequest(_ context.Context, number int) (*PullRequest, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.decrementRateLimit()

	if m.onGetPullRequest != nil {
		return m.onGetPullRequest(number)
	}

	pr, exists := m.prs[number]
	if !exists {
		return nil, nil
	}
	return pr, nil
}

// ListDiscussions returns all mock discussions, optionally filtered by the provided options.
func (m *MockClient) ListDiscussions(_ context.Context, opts ListOptions) ([]*Discussion, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.decrementRateLimit()

	if m.onListDiscussions != nil {
		return m.onListDiscussions(opts)
	}

	discussions := make([]*Discussion, 0, len(m.discussions))
	for _, d := range m.discussions {
		discussions = append(discussions, d)
	}
	return discussions, nil
}

// GetDiscussion retrieves a mock discussion by number, returning nil if not found.
func (m *MockClient) GetDiscussion(_ context.Context, number int) (*Discussion, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.decrementRateLimit()

	if m.onGetDiscussion != nil {
		return m.onGetDiscussion(number)
	}

	d, exists := m.discussions[number]
	if !exists {
		return nil, nil
	}
	return d, nil
}

// decrementRateLimit simulates rate limit consumption (must hold lock)
func (m *MockClient) decrementRateLimit() {
	if m.rateLimit.Remaining > 0 {
		m.rateLimit.Remaining--
		m.rateLimit.Used++
	}
}

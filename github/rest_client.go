package github

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

// RestClient implements the Client interface using GitHub REST API.
type RestClient struct {
	httpClient *http.Client
	baseURL    string
	token      string
	owner      string
	repo       string

	// Rate limiting
	mu          sync.RWMutex
	rateLimit   *RateLimit
	rateLimitMu sync.Mutex // Separate lock for wait operations
}

// NewRestClient creates a new GitHub REST API client.
func NewRestClient(owner, repo, token string) *RestClient {
	return &RestClient{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		baseURL: "https://api.github.com",
		token:   token,
		owner:   owner,
		repo:    repo,
		rateLimit: &RateLimit{
			Limit:     5000,
			Remaining: 5000,
			Reset:     time.Now().Add(1 * time.Hour),
			Used:      0,
		},
	}
}

// doRequest executes an HTTP request with authentication and rate limit tracking.
func (c *RestClient) doRequest(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
	// Build full URL
	fullURL := c.baseURL + path

	// Encode body if provided
	var bodyReader io.Reader
	if body != nil {
		bodyJSON, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(bodyJSON)
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("create HTTP request: %w", err)
	}

	// Set headers
	if c.token != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.token))
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	// Execute request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute HTTP request: %w", err)
	}

	// Update rate limit from response headers
	c.updateRateLimitFromHeaders(resp.Header)

	// Handle rate limiting
	if resp.StatusCode == http.StatusTooManyRequests {
		resp.Body.Close()
		return nil, fmt.Errorf("rate limit exceeded")
	}

	return resp, nil
}

// updateRateLimitFromHeaders extracts rate limit info from response headers.
func (c *RestClient) updateRateLimitFromHeaders(headers http.Header) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if limit := headers.Get("X-RateLimit-Limit"); limit != "" {
		if val, err := strconv.Atoi(limit); err == nil {
			c.rateLimit.Limit = val
		}
	}
	if remaining := headers.Get("X-RateLimit-Remaining"); remaining != "" {
		if val, err := strconv.Atoi(remaining); err == nil {
			c.rateLimit.Remaining = val
		}
	}
	if reset := headers.Get("X-RateLimit-Reset"); reset != "" {
		if val, err := strconv.ParseInt(reset, 10, 64); err == nil {
			c.rateLimit.Reset = time.Unix(val, 0)
		}
	}
	if used := headers.Get("X-RateLimit-Used"); used != "" {
		if val, err := strconv.Atoi(used); err == nil {
			c.rateLimit.Used = val
		}
	}
}

// ListIssues lists issues in the repository.
func (c *RestClient) ListIssues(ctx context.Context, opts ListOptions) ([]*Issue, error) {
	path := fmt.Sprintf("/repos/%s/%s/issues", c.owner, c.repo)

	// Build query parameters
	params := url.Values{}
	if opts.Page > 0 {
		params.Set("page", strconv.Itoa(opts.Page))
	}
	if opts.PerPage > 0 {
		params.Set("per_page", strconv.Itoa(opts.PerPage))
	}
	if opts.Since != "" {
		params.Set("since", opts.Since)
	}
	if opts.State != "" {
		params.Set("state", opts.State)
	}
	if opts.Labels != "" {
		params.Set("labels", opts.Labels)
	}
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	resp, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}

	var issues []*Issue
	if err := json.NewDecoder(resp.Body).Decode(&issues); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return issues, nil
}

// GetIssue retrieves a single issue by number.
func (c *RestClient) GetIssue(ctx context.Context, number int) (*Issue, error) {
	path := fmt.Sprintf("/repos/%s/%s/issues/%d", c.owner, c.repo, number)

	resp, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil // Not found is not an error
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}

	var issue Issue
	if err := json.NewDecoder(resp.Body).Decode(&issue); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return &issue, nil
}

// CreateIssue creates a new issue.
func (c *RestClient) CreateIssue(ctx context.Context, req CreateIssueRequest) (*Issue, error) {
	path := fmt.Sprintf("/repos/%s/%s/issues", c.owner, c.repo)

	resp, err := c.doRequest(ctx, "POST", path, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}

	var issue Issue
	if err := json.NewDecoder(resp.Body).Decode(&issue); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return &issue, nil
}

// UpdateIssue updates an existing issue.
func (c *RestClient) UpdateIssue(ctx context.Context, number int, req UpdateIssueRequest) (*Issue, error) {
	path := fmt.Sprintf("/repos/%s/%s/issues/%d", c.owner, c.repo, number)

	resp, err := c.doRequest(ctx, "PATCH", path, req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}

	var issue Issue
	if err := json.NewDecoder(resp.Body).Decode(&issue); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return &issue, nil
}

// CloseIssue closes an issue.
func (c *RestClient) CloseIssue(ctx context.Context, number int) error {
	state := "closed"
	req := UpdateIssueRequest{
		State: &state,
	}

	_, err := c.UpdateIssue(ctx, number, req)
	return err
}

// AddIssueComment adds a comment to an issue.
func (c *RestClient) AddIssueComment(ctx context.Context, number int, body string) error {
	path := fmt.Sprintf("/repos/%s/%s/issues/%d/comments", c.owner, c.repo, number)

	commentReq := map[string]string{
		"body": body,
	}

	resp, err := c.doRequest(ctx, "POST", path, commentReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("status %d: %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// ListPullRequests lists pull requests in the repository.
func (c *RestClient) ListPullRequests(ctx context.Context, opts ListOptions) ([]*PullRequest, error) {
	path := fmt.Sprintf("/repos/%s/%s/pulls", c.owner, c.repo)

	// Build query parameters
	params := url.Values{}
	if opts.Page > 0 {
		params.Set("page", strconv.Itoa(opts.Page))
	}
	if opts.PerPage > 0 {
		params.Set("per_page", strconv.Itoa(opts.PerPage))
	}
	if opts.State != "" {
		params.Set("state", opts.State)
	}
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	resp, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}

	var prs []*PullRequest
	if err := json.NewDecoder(resp.Body).Decode(&prs); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return prs, nil
}

// GetPullRequest retrieves a single PR by number.
func (c *RestClient) GetPullRequest(ctx context.Context, number int) (*PullRequest, error) {
	path := fmt.Sprintf("/repos/%s/%s/pulls/%d", c.owner, c.repo, number)

	resp, err := c.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, nil // Not found is not an error
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}

	var pr PullRequest
	if err := json.NewDecoder(resp.Body).Decode(&pr); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}

	return &pr, nil
}

// ListDiscussions lists discussions (GraphQL - stub for now).
func (c *RestClient) ListDiscussions(ctx context.Context, opts ListOptions) ([]*Discussion, error) {
	// TODO: Implement GraphQL client for discussions
	return nil, fmt.Errorf("discussions require GraphQL API (not yet implemented)")
}

// GetDiscussion retrieves a single discussion (GraphQL - stub for now).
func (c *RestClient) GetDiscussion(ctx context.Context, number int) (*Discussion, error) {
	// TODO: Implement GraphQL client for discussions
	return nil, fmt.Errorf("discussions require GraphQL API (not yet implemented)")
}

// GetRateLimit retrieves current rate limit status.
func (c *RestClient) GetRateLimit(ctx context.Context) (*RateLimit, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Return a copy to avoid race conditions
	return &RateLimit{
		Limit:     c.rateLimit.Limit,
		Remaining: c.rateLimit.Remaining,
		Reset:     c.rateLimit.Reset,
		Used:      c.rateLimit.Used,
	}, nil
}

// WaitForRateLimit blocks until rate limit allows request.
func (c *RestClient) WaitForRateLimit(ctx context.Context) error {
	c.rateLimitMu.Lock()
	defer c.rateLimitMu.Unlock()

	c.mu.RLock()
	remaining := c.rateLimit.Remaining
	reset := c.rateLimit.Reset
	c.mu.RUnlock()

	// If we have remaining requests, return immediately
	if remaining > 0 {
		return nil
	}

	// Calculate wait duration
	waitDuration := time.Until(reset)
	if waitDuration < 0 {
		waitDuration = 0
	}

	// Wait until reset or context cancellation
	timer := time.NewTimer(waitDuration)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

package github

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
)

// MockRESTServer provides a mock GitHub REST API server for testing
type MockRESTServer struct {
	Server      *httptest.Server
	t           *testing.T
	fixtures    map[string]string // URL pattern -> fixture file path
	requestLog  []MockRequest
	rateLimited bool
}

// MockRequest records an API request for verification
type MockRequest struct {
	Method string
	Path   string
	Query  map[string]string
}

// NewMockRESTServer creates a new mock GitHub REST API server
func NewMockRESTServer(t *testing.T) *MockRESTServer {
	t.Helper()

	mock := &MockRESTServer{
		t:          t,
		fixtures:   make(map[string]string),
		requestLog: []MockRequest{},
	}

	mock.Server = httptest.NewServer(http.HandlerFunc(mock.handler))

	return mock
}

// RegisterFixture registers a fixture for a specific endpoint
//
// Example:
//
//	mock.RegisterFixture("/repos/c360/semstreams/issues/42", "test/fixtures/github/issue_with_spec_refs.json")
func (m *MockRESTServer) RegisterFixture(urlPattern, fixturePath string) {
	m.fixtures[urlPattern] = fixturePath
}

// RegisterIssue registers a fixture for an issue endpoint
func (m *MockRESTServer) RegisterIssue(owner, repo string, number int, fixturePath string) {
	pattern := fmt.Sprintf("/repos/%s/%s/issues/%d", owner, repo, number)
	m.RegisterFixture(pattern, fixturePath)
}

// RegisterIssues registers a fixture for the issues list endpoint
func (m *MockRESTServer) RegisterIssues(owner, repo string, fixturePath string) {
	pattern := fmt.Sprintf("/repos/%s/%s/issues", owner, repo)
	m.RegisterFixture(pattern, fixturePath)
}

// RegisterPR registers a fixture for a pull request endpoint
func (m *MockRESTServer) RegisterPR(owner, repo string, number int, fixturePath string) {
	pattern := fmt.Sprintf("/repos/%s/%s/pulls/%d", owner, repo, number)
	m.RegisterFixture(pattern, fixturePath)
}

// RegisterPRs registers a fixture for the pull requests list endpoint
func (m *MockRESTServer) RegisterPRs(owner, repo string, fixturePath string) {
	pattern := fmt.Sprintf("/repos/%s/%s/pulls", owner, repo)
	m.RegisterFixture(pattern, fixturePath)
}

// SimulateRateLimit causes the server to return 429 Too Many Requests
func (m *MockRESTServer) SimulateRateLimit(enabled bool) {
	m.rateLimited = enabled
}

// GetRequestLog returns all recorded requests
func (m *MockRESTServer) GetRequestLog() []MockRequest {
	return m.requestLog
}

// ClearRequestLog clears the request log
func (m *MockRESTServer) ClearRequestLog() {
	m.requestLog = []MockRequest{}
}

// Close shuts down the mock server
func (m *MockRESTServer) Close() {
	m.Server.Close()
}

// handler handles incoming HTTP requests
func (m *MockRESTServer) handler(w http.ResponseWriter, r *http.Request) {
	// Log the request
	query := make(map[string]string)
	for k, v := range r.URL.Query() {
		if len(v) > 0 {
			query[k] = v[0]
		}
	}
	m.requestLog = append(m.requestLog, MockRequest{
		Method: r.Method,
		Path:   r.URL.Path,
		Query:  query,
	})

	// Simulate rate limiting
	if m.rateLimited {
		w.Header().Set("X-RateLimit-Remaining", "0")
		w.Header().Set("X-RateLimit-Reset", "1234567890")
		w.WriteHeader(http.StatusTooManyRequests)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "API rate limit exceeded",
		})
		return
	}

	// Set common headers
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-RateLimit-Limit", "5000")
	w.Header().Set("X-RateLimit-Remaining", "4999")

	// Find matching fixture
	fixturePath := m.findFixture(r.URL.Path)
	if fixturePath == "" {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{
			"message": "Not Found",
		})
		return
	}

	// Load and return fixture
	data, err := os.ReadFile(fixturePath)
	if err != nil {
		m.t.Fatalf("failed to load fixture %s: %v", fixturePath, err)
	}

	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

// findFixture finds the best matching fixture for a path
func (m *MockRESTServer) findFixture(path string) string {
	// Try exact match first
	if fixture, ok := m.fixtures[path]; ok {
		return fixture
	}

	// Try pattern matching (simple wildcard support)
	for pattern, fixture := range m.fixtures {
		if matchPattern(pattern, path) {
			return fixture
		}
	}

	return ""
}

// matchPattern checks if a path matches a pattern
// Supports simple * wildcard matching
func matchPattern(pattern, path string) bool {
	// Split by * and check segments
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return pattern == path
	}

	// Check prefix
	if !strings.HasPrefix(path, parts[0]) {
		return false
	}

	// Check suffix
	if !strings.HasSuffix(path, parts[len(parts)-1]) {
		return false
	}

	return true
}

// CreatePaginatedResponse creates a paginated response with Link header
func CreatePaginatedResponse(items interface{}, page, perPage, total int) ([]byte, map[string]string) {
	data, _ := json.Marshal(items)

	headers := make(map[string]string)
	if page*perPage < total {
		nextPage := page + 1
		headers["Link"] = fmt.Sprintf(`<https://api.github.com/resource?page=%d&per_page=%d>; rel="next"`, nextPage, perPage)
	}

	return data, headers
}

// ParseSinceParameter extracts the 'since' timestamp from query parameters
func ParseSinceParameter(query map[string]string) int64 {
	if since, ok := query["since"]; ok {
		ts, _ := strconv.ParseInt(since, 10, 64)
		return ts
	}
	return 0
}

package github

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

// MockGraphQLServer provides a mock GitHub GraphQL API server for testing
type MockGraphQLServer struct {
	Server     *httptest.Server
	t          *testing.T
	queries    map[string]string // query name -> fixture file path
	requestLog []GraphQLRequest
}

// GraphQLRequest represents a GraphQL query request
type GraphQLRequest struct {
	Query     string                 `json:"query"`
	Variables map[string]interface{} `json:"variables"`
}

// GraphQLResponse represents a GraphQL response
type GraphQLResponse struct {
	Data   interface{} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors,omitempty"`
}

// NewMockGraphQLServer creates a new mock GitHub GraphQL API server
func NewMockGraphQLServer(t *testing.T) *MockGraphQLServer {
	t.Helper()

	mock := &MockGraphQLServer{
		t:          t,
		queries:    make(map[string]string),
		requestLog: []GraphQLRequest{},
	}

	mock.Server = httptest.NewServer(http.HandlerFunc(mock.handler))

	return mock
}

// RegisterQuery registers a fixture for a specific GraphQL query
//
// Example:
//
//	mock.RegisterQuery("GetDiscussion", "test/fixtures/github/discussion_with_answer.json")
func (m *MockGraphQLServer) RegisterQuery(queryName, fixturePath string) {
	m.queries[queryName] = fixturePath
}

// RegisterDiscussion registers a fixture for a discussion query
func (m *MockGraphQLServer) RegisterDiscussion(fixturePath string) {
	m.RegisterQuery("discussion", fixturePath)
}

// RegisterDiscussions registers a fixture for discussions list query
func (m *MockGraphQLServer) RegisterDiscussions(fixturePath string) {
	m.RegisterQuery("discussions", fixturePath)
}

// GetRequestLog returns all recorded GraphQL requests
func (m *MockGraphQLServer) GetRequestLog() []GraphQLRequest {
	return m.requestLog
}

// ClearRequestLog clears the request log
func (m *MockGraphQLServer) ClearRequestLog() {
	m.requestLog = []GraphQLRequest{}
}

// Close shuts down the mock server
func (m *MockGraphQLServer) Close() {
	m.Server.Close()
}

// handler handles incoming GraphQL requests
func (m *MockGraphQLServer) handler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	// Parse GraphQL request
	var req GraphQLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(GraphQLResponse{
			Errors: []struct {
				Message string `json:"message"`
			}{
				{Message: "Invalid request body"},
			},
		})
		return
	}

	// Log the request
	m.requestLog = append(m.requestLog, req)

	// Detect query type
	queryType := detectQueryType(req.Query)
	if queryType == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(GraphQLResponse{
			Errors: []struct {
				Message string `json:"message"`
			}{
				{Message: "Unknown query type"},
			},
		})
		return
	}

	// Find matching fixture
	fixturePath, ok := m.queries[queryType]
	if !ok {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(GraphQLResponse{
			Data: map[string]interface{}{
				queryType: nil,
			},
		})
		return
	}

	// Load fixture
	data, err := os.ReadFile(fixturePath)
	if err != nil {
		m.t.Fatalf("failed to load fixture %s: %v", fixturePath, err)
	}

	// Parse fixture data
	var fixtureData interface{}
	if err := json.Unmarshal(data, &fixtureData); err != nil {
		m.t.Fatalf("failed to parse fixture %s: %v", fixturePath, err)
	}

	// Return GraphQL response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(GraphQLResponse{
		Data: map[string]interface{}{
			queryType: fixtureData,
		},
	})
}

// detectQueryType extracts the query type from a GraphQL query string
// Simple heuristic: looks for common query patterns
func detectQueryType(query string) string {
	// Check for repository query (wraps discussions, etc.)
	if contains(query, "repository(") {
		return "repository"
	}

	// Check for discussion query
	if contains(query, "discussion(") || contains(query, "discussion {") {
		return "discussion"
	}

	// Check for discussions query
	if contains(query, "discussions(") || contains(query, "discussions {") {
		return "discussions"
	}

	return ""
}

// contains checks if a string contains a substring (case-insensitive)
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		indexOfCaseInsensitive(s, substr) >= 0)
}

// indexOfCaseInsensitive finds the index of substr in s (case-insensitive)
func indexOfCaseInsensitive(s, substr string) int {
	sLower := toLower(s)
	substrLower := toLower(substr)

	for i := 0; i <= len(s)-len(substr); i++ {
		if sLower[i:i+len(substr)] == substrLower {
			return i
		}
	}
	return -1
}

// toLower converts a string to lowercase
func toLower(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c = c + ('a' - 'A')
		}
		result[i] = c
	}
	return string(result)
}

// CreateGraphQLResponse creates a GraphQL response with data
func CreateGraphQLResponse(queryType string, data interface{}) []byte {
	resp := GraphQLResponse{
		Data: map[string]interface{}{
			queryType: data,
		},
	}
	result, _ := json.Marshal(resp)
	return result
}

// CreateGraphQLError creates a GraphQL error response
func CreateGraphQLError(message string) []byte {
	resp := GraphQLResponse{
		Errors: []struct {
			Message string `json:"message"`
		}{
			{Message: message},
		},
	}
	result, _ := json.Marshal(resp)
	return result
}

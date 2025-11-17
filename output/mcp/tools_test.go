package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockGraphQLServer creates a test HTTP server that mocks GraphQL responses
func mockGraphQLServer(t *testing.T, handler func(w http.ResponseWriter, r *http.Request)) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(handler))
}

func TestServer_GetIssue(t *testing.T) {
	// Mock GraphQL server
	server := mockGraphQLServer(t, func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		// Parse request
		var req graphQLRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		require.NoError(t, err)

		// Verify query contains expected fields
		assert.Contains(t, req.Query, "issue(number: $number)")
		assert.Contains(t, req.Query, "number")
		assert.Contains(t, req.Query, "title")

		// Return mock response
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"issue": map[string]interface{}{
					"id":        "org.semmem.github.issues.42",
					"number":    42,
					"title":     "Test Issue",
					"state":     "open",
					"labels":    []string{"bug", "priority-high"},
					"assignees": []string{"developer1"},
					"author":    "user1",
					"githubUrl": "https://github.com/org/repo/issues/42",
					"body":      "This is a test issue",
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})
	defer server.Close()

	// Create MCP server with mock GraphQL URL
	cfg := DefaultConfig()
	cfg.GraphQLURL = server.URL

	mcpServer := &Server{
		config:        cfg,
		graphqlClient: NewGraphQLClient(cfg.GraphQLURL),
	}

	// Test GetIssue
	ctx := context.Background()
	input := GetIssueInput{
		Number: 42,
	}

	result, err := mcpServer.GetIssue(ctx, input)
	require.NoError(t, err)
	require.NotNil(t, result)

	// Verify result
	assert.Equal(t, "org.semmem.github.issues.42", result["id"])
	assert.Equal(t, float64(42), result["number"]) // JSON numbers are float64
	assert.Equal(t, "Test Issue", result["title"])
	assert.Equal(t, "open", result["state"])
}

func TestServer_GetIssue_WithRelationships(t *testing.T) {
	// Mock GraphQL server
	server := mockGraphQLServer(t, func(w http.ResponseWriter, r *http.Request) {
		// Parse request
		var req graphQLRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		require.NoError(t, err)

		// Verify relationship fields are included
		assert.Contains(t, req.Query, "implements")
		assert.Contains(t, req.Query, "fixedBy")

		// Return mock response with relationships
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"issue": map[string]interface{}{
					"id":     "org.semmem.github.issues.42",
					"number": 42,
					"title":  "Test Issue",
					"state":  "open",
					"implements": []interface{}{
						map[string]interface{}{
							"id":      "org.semmem.specs.auth",
							"title":   "Authentication Spec",
							"status":  "active",
							"version": "1.0.0",
						},
					},
					"fixedBy": []interface{}{
						map[string]interface{}{
							"id":     "org.semmem.github.prs.123",
							"number": 123,
							"title":  "Fix authentication bug",
							"state":  "merged",
							"author": "developer1",
						},
					},
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})
	defer server.Close()

	// Create MCP server
	cfg := DefaultConfig()
	cfg.GraphQLURL = server.URL

	mcpServer := &Server{
		config:        cfg,
		graphqlClient: NewGraphQLClient(cfg.GraphQLURL),
	}

	// Test GetIssue with relationships
	ctx := context.Background()
	input := GetIssueInput{
		Number:            42,
		IncludeImplements: true,
		IncludeFixedBy:    true,
	}

	result, err := mcpServer.GetIssue(ctx, input)
	require.NoError(t, err)
	require.NotNil(t, result)

	// Verify relationships are included
	implements, ok := result["implements"].([]interface{})
	require.True(t, ok)
	assert.Len(t, implements, 1)

	fixedBy, ok := result["fixedBy"].([]interface{})
	require.True(t, ok)
	assert.Len(t, fixedBy, 1)
}

func TestServer_GetDiscussion(t *testing.T) {
	// Mock GraphQL server
	server := mockGraphQLServer(t, func(w http.ResponseWriter, _ *http.Request) {
		// Return mock response
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"discussion": map[string]interface{}{
					"id":        "org.semmem.github.discussions.10",
					"number":    10,
					"title":     "How to use authentication?",
					"category":  "Q&A",
					"answered":  true,
					"author":    "user1",
					"githubUrl": "https://github.com/org/repo/discussions/10",
					"body":      "I need help with authentication",
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})
	defer server.Close()

	// Create MCP server
	cfg := DefaultConfig()
	cfg.GraphQLURL = server.URL

	mcpServer := &Server{
		config:        cfg,
		graphqlClient: NewGraphQLClient(cfg.GraphQLURL),
	}

	// Test GetDiscussion
	ctx := context.Background()
	input := GetDiscussionInput{
		Number: 10,
	}

	result, err := mcpServer.GetDiscussion(ctx, input)
	require.NoError(t, err)
	require.NotNil(t, result)

	// Verify result
	assert.Equal(t, "org.semmem.github.discussions.10", result["id"])
	assert.Equal(t, float64(10), result["number"])
	assert.Equal(t, "How to use authentication?", result["title"])
	assert.Equal(t, "Q&A", result["category"])
	assert.Equal(t, true, result["answered"])
}

func TestServer_GetPR(t *testing.T) {
	// Mock GraphQL server
	server := mockGraphQLServer(t, func(w http.ResponseWriter, _ *http.Request) {
		// Return mock response
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"pullRequest": map[string]interface{}{
					"id":            "org.semmem.github.prs.123",
					"number":        123,
					"title":         "Implement JWT authentication",
					"state":         "merged",
					"isDraft":       false,
					"author":        "developer1",
					"baseBranch":    "main",
					"headBranch":    "feature/jwt",
					"githubUrl":     "https://github.com/org/repo/pull/123",
					"approvalCount": 2,
					"additions":     342,
					"deletions":     28,
					"filesChanged":  15,
					"body":          "Implements JWT authentication",
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})
	defer server.Close()

	// Create MCP server
	cfg := DefaultConfig()
	cfg.GraphQLURL = server.URL

	mcpServer := &Server{
		config:        cfg,
		graphqlClient: NewGraphQLClient(cfg.GraphQLURL),
	}

	// Test GetPR
	ctx := context.Background()
	input := GetPRInput{
		Number: 123,
	}

	result, err := mcpServer.GetPR(ctx, input)
	require.NoError(t, err)
	require.NotNil(t, result)

	// Verify result
	assert.Equal(t, "org.semmem.github.prs.123", result["id"])
	assert.Equal(t, float64(123), result["number"])
	assert.Equal(t, "Implement JWT authentication", result["title"])
	assert.Equal(t, "merged", result["state"])
	assert.Equal(t, float64(2), result["approvalCount"])
}

func TestServer_SearchIssues(t *testing.T) {
	// Mock GraphQL server
	server := mockGraphQLServer(t, func(w http.ResponseWriter, r *http.Request) {
		// Parse request
		var req graphQLRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		require.NoError(t, err)

		// Check if semantic search or list query
		if req.Variables["query"] != nil {
			assert.Contains(t, req.Query, "searchIssues")
		} else {
			assert.Contains(t, req.Query, "issues(")
		}

		// Return mock response
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"issues": []interface{}{
					map[string]interface{}{
						"id":        "org.semmem.github.issues.1",
						"number":    1,
						"title":     "First issue",
						"state":     "open",
						"labels":    []string{"bug"},
						"author":    "user1",
						"githubUrl": "https://github.com/org/repo/issues/1",
					},
					map[string]interface{}{
						"id":        "org.semmem.github.issues.2",
						"number":    2,
						"title":     "Second issue",
						"state":     "closed",
						"labels":    []string{"feature"},
						"author":    "user2",
						"githubUrl": "https://github.com/org/repo/issues/2",
					},
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})
	defer server.Close()

	// Create MCP server
	cfg := DefaultConfig()
	cfg.GraphQLURL = server.URL

	mcpServer := &Server{
		config:        cfg,
		graphqlClient: NewGraphQLClient(cfg.GraphQLURL),
	}

	// Test SearchIssues with filters
	ctx := context.Background()
	input := SearchIssuesInput{
		State: "open",
		Limit: 10,
	}

	results, err := mcpServer.SearchIssues(ctx, input)
	require.NoError(t, err)
	require.NotNil(t, results)
	assert.Len(t, results, 2)
}

func TestServer_TraceWorkflow(t *testing.T) {
	// Mock GraphQL server
	server := mockGraphQLServer(t, func(w http.ResponseWriter, _ *http.Request) {
		// Return mock response with entity and relationships
		response := map[string]interface{}{
			"data": map[string]interface{}{
				"entity": map[string]interface{}{
					"id":     "org.semmem.github.issues.42",
					"number": 42,
					"title":  "Test Issue",
					"state":  "open",
					"implements": []interface{}{
						map[string]interface{}{
							"id":    "org.semmem.specs.auth",
							"title": "Authentication Spec",
						},
					},
					"fixedBy": []interface{}{
						map[string]interface{}{
							"id":     "org.semmem.github.prs.123",
							"number": 123,
							"title":  "Fix issue",
						},
					},
					"discussedIn": []interface{}{
						map[string]interface{}{
							"id":     "org.semmem.github.discussions.10",
							"number": 10,
							"title":  "Discussion about issue",
						},
					},
				},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	})
	defer server.Close()

	// Create MCP server
	cfg := DefaultConfig()
	cfg.GraphQLURL = server.URL

	mcpServer := &Server{
		config:        cfg,
		graphqlClient: NewGraphQLClient(cfg.GraphQLURL),
	}

	// Test TraceWorkflow
	ctx := context.Background()
	input := TraceWorkflowInput{
		EntityID: "org.semmem.github.issues.42",
	}

	result, err := mcpServer.TraceWorkflow(ctx, input)
	require.NoError(t, err)
	require.NotNil(t, result)

	// Verify entity is included
	entity, ok := result["entity"].(map[string]interface{})
	require.True(t, ok)
	assert.Equal(t, "org.semmem.github.issues.42", entity["id"])

	// Verify relationship counts
	relationships, ok := result["relationships"].(map[string]int)
	require.True(t, ok)
	assert.Equal(t, 1, relationships["implements"])
	assert.Equal(t, 1, relationships["fixedBy"])
	assert.Equal(t, 1, relationships["discussedIn"])
}

func TestBuildIssueQuery_MinimalFields(t *testing.T) {
	mcpServer := &Server{}

	input := GetIssueInput{
		Number: 42,
	}

	query := mcpServer.buildIssueQuery(input)

	// Should contain basic fields
	assert.Contains(t, query, "query GetIssue")
	assert.Contains(t, query, "issue(number: $number)")
	assert.Contains(t, query, "id")
	assert.Contains(t, query, "title")
	assert.Contains(t, query, "state")

	// Should NOT contain relationship fields
	assert.NotContains(t, query, "implements")
	assert.NotContains(t, query, "fixedBy")
}

func TestBuildIssueQuery_WithRelationships(t *testing.T) {
	mcpServer := &Server{}

	input := GetIssueInput{
		Number:            42,
		IncludeImplements: true,
		IncludeFixedBy:    true,
	}

	query := mcpServer.buildIssueQuery(input)

	// Should contain relationship fields
	assert.Contains(t, query, "implements")
	assert.Contains(t, query, "fixedBy")
}

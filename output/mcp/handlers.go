package mcp

import (
	"context"
	"encoding/json"
	"fmt"
)

// MCP tool handler implementations that wrap the GraphQL query methods

// handleGetEntity retrieves any entity by ID
func (s *Server) handleGetEntity(ctx context.Context, args map[string]interface{}) (*ToolsCallResponse, error) {
	// Extract ID
	id, ok := args["id"].(string)
	if !ok || id == "" {
		return nil, fmt.Errorf("id parameter is required")
	}

	// Query entity via GraphQL
	query := `
		query GetEntity($id: ID!) {
			entity(id: $id) {
				... on Spec {
					id title status version category lastModified content
				}
				... on Doc {
					id title filePath category lastModified content
				}
				... on Issue {
					id number title state labels assignees author createdAt updatedAt githubUrl body
				}
				... on Discussion {
					id number title category answered author createdAt updatedAt githubUrl body
				}
				... on PullRequest {
					id number title state isDraft author baseBranch headBranch labels
					createdAt updatedAt mergedAt mergedBy githubUrl additions deletions filesChanged body
				}
				... on Decision {
					id title decision rationale status date context problem filePath lastModified
				}
			}
		}
	`

	variables := map[string]interface{}{"id": id}
	data, err := s.graphqlClient.Query(ctx, query, variables)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	return &ToolsCallResponse{
		Content: []ContentItem{
			{
				Type: "text",
				Text: string(data),
			},
		},
	}, nil
}

// handleGetSpec retrieves a spec by ID with relationships
func (s *Server) handleGetSpec(ctx context.Context, args map[string]interface{}) (*ToolsCallResponse, error) {
	id, ok := args["id"].(string)
	if !ok || id == "" {
		return nil, fmt.Errorf("id parameter is required")
	}

	query := `
		query GetSpec($id: ID!) {
			spec(id: $id) {
				id title status version category lastModified content
				dependencies { id title status }
				dependents { id title status }
				relatedDocs { id title filePath }
				implementedBy { id number title state }
				discussedIn { id number title category }
				impactedByDecisions { id title status date }
			}
		}
	`

	variables := map[string]interface{}{"id": id}
	data, err := s.graphqlClient.Query(ctx, query, variables)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	return &ToolsCallResponse{
		Content: []ContentItem{
			{
				Type: "text",
				Text: string(data),
			},
		},
	}, nil
}

// handleGetIssue retrieves an issue by number with relationships
func (s *Server) handleGetIssue(ctx context.Context, args map[string]interface{}) (*ToolsCallResponse, error) {
	// Handle both float64 (from JSON) and int
	var number int
	switch v := args["number"].(type) {
	case float64:
		number = int(v)
	case int:
		number = v
	default:
		return nil, fmt.Errorf("number parameter is required and must be a number")
	}

	input := GetIssueInput{
		Number:             number,
		IncludeImplements:  true,
		IncludeFixedBy:     true,
		IncludeDiscussions: true,
	}

	result, err := s.GetIssue(ctx, input)
	if err != nil {
		return nil, err
	}

	resultJSON, _ := json.Marshal(result)
	return &ToolsCallResponse{
		Content: []ContentItem{
			{
				Type: "text",
				Text: string(resultJSON),
			},
		},
	}, nil
}

// handleListSpecs lists specifications with filters
func (s *Server) handleListSpecs(ctx context.Context, args map[string]interface{}) (*ToolsCallResponse, error) {
	var status, category *string
	limit := s.config.MaxSearchResults

	if v, ok := args["status"].(string); ok {
		status = &v
	}
	if v, ok := args["category"].(string); ok {
		category = &v
	}
	if v, ok := args["limit"].(float64); ok {
		limit = int(v)
	}

	query := `
		query ListSpecs($status: String, $category: String, $limit: Int) {
			specs(status: $status, category: $category, limit: $limit) {
				id title status version category lastModified
			}
		}
	`

	variables := map[string]interface{}{"limit": limit}
	if status != nil {
		variables["status"] = *status
	}
	if category != nil {
		variables["category"] = *category
	}

	data, err := s.graphqlClient.Query(ctx, query, variables)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	return &ToolsCallResponse{
		Content: []ContentItem{
			{
				Type: "text",
				Text: string(data),
			},
		},
	}, nil
}

// handleListIssues lists issues with filters
func (s *Server) handleListIssues(ctx context.Context, args map[string]interface{}) (*ToolsCallResponse, error) {
	input := SearchIssuesInput{
		Limit: s.config.MaxSearchResults,
	}

	if v, ok := args["state"].(string); ok {
		input.State = v
	}
	if v, ok := args["assignee"].(string); ok {
		input.Assignee = v
	}
	if v, ok := args["labels"].([]interface{}); ok {
		labels := make([]string, len(v))
		for i, label := range v {
			if s, ok := label.(string); ok {
				labels[i] = s
			}
		}
		input.Labels = labels
	}
	if v, ok := args["limit"].(float64); ok {
		input.Limit = int(v)
	}

	result, err := s.SearchIssues(ctx, input)
	if err != nil {
		return nil, err
	}

	resultJSON, _ := json.Marshal(result)
	return &ToolsCallResponse{
		Content: []ContentItem{
			{
				Type: "text",
				Text: string(resultJSON),
			},
		},
	}, nil
}

// handleSearchEntities searches across all entity types
func (s *Server) handleSearchEntities(ctx context.Context, args map[string]interface{}) (*ToolsCallResponse, error) {
	query, ok := args["query"].(string)
	if !ok || query == "" {
		return nil, fmt.Errorf("query parameter is required")
	}

	var types []string
	if v, ok := args["types"].([]interface{}); ok {
		types = make([]string, len(v))
		for i, t := range v {
			if s, ok := t.(string); ok {
				types[i] = s
			}
		}
	}

	limit := 20
	if v, ok := args["limit"].(float64); ok {
		limit = int(v)
	}

	// Build search query based on types
	gqlQuery := `
		query Search($query: String!, $types: [String!], $limit: Int) {
			search(query: $query, types: $types, limit: $limit) {
				... on Spec { id title status }
				... on Issue { id number title state }
				... on Discussion { id number title category }
				... on PullRequest { id number title state }
				... on Decision { id title status }
				... on Doc { id title filePath }
			}
		}
	`

	variables := map[string]interface{}{
		"query": query,
		"limit": limit,
	}
	if len(types) > 0 {
		variables["types"] = types
	}

	data, err := s.graphqlClient.Query(ctx, gqlQuery, variables)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	return &ToolsCallResponse{
		Content: []ContentItem{
			{
				Type: "text",
				Text: string(data),
			},
		},
	}, nil
}

// handleTraceWorkflow traces relationships for an entity
func (s *Server) handleTraceWorkflow(ctx context.Context, args map[string]interface{}) (*ToolsCallResponse, error) {
	entityID, ok := args["entity_id"].(string)
	if !ok || entityID == "" {
		return nil, fmt.Errorf("entity_id parameter is required")
	}

	maxDepth := s.config.MaxRelationshipDepth
	if v, ok := args["max_depth"].(float64); ok {
		maxDepth = int(v)
	}

	input := TraceWorkflowInput{
		EntityID: entityID,
		MaxDepth: maxDepth,
	}

	result, err := s.TraceWorkflow(ctx, input)
	if err != nil {
		return nil, err
	}

	resultJSON, _ := json.Marshal(result)
	return &ToolsCallResponse{
		Content: []ContentItem{
			{
				Type: "text",
				Text: string(resultJSON),
			},
		},
	}, nil
}

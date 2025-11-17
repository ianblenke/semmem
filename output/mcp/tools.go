package mcp

import (
	"context"
	"fmt"
	"strings"

	"github.com/c360/semstreams/errors"
)

// Tool input/output types for GitHub entities

// GetIssueInput is the input for semmem_get_issue tool
type GetIssueInput struct {
	Number             int  `json:"number"`
	IncludeImplements  bool `json:"include_implements,omitempty"`
	IncludeFixedBy     bool `json:"include_fixed_by,omitempty"`
	IncludeDiscussions bool `json:"include_discussions,omitempty"`
}

// GetDiscussionInput is the input for semmem_get_discussion tool
type GetDiscussionInput struct {
	Number            int  `json:"number"`
	IncludeComments   bool `json:"include_comments,omitempty"`
	IncludeReferences bool `json:"include_references,omitempty"`
	IncludeIssues     bool `json:"include_issues,omitempty"`
}

// GetPRInput is the input for semmem_get_pr tool
type GetPRInput struct {
	Number             int  `json:"number"`
	IncludeReviews     bool `json:"include_reviews,omitempty"`
	IncludeImplements  bool `json:"include_implements,omitempty"`
	IncludeFixes       bool `json:"include_fixes,omitempty"`
	IncludeDiscussions bool `json:"include_discussions,omitempty"`
}

// SearchIssuesInput is the input for semmem_search_issues tool
type SearchIssuesInput struct {
	Query    string   `json:"query,omitempty"`
	State    string   `json:"state,omitempty"`
	Labels   []string `json:"labels,omitempty"`
	Assignee string   `json:"assignee,omitempty"`
	Limit    int      `json:"limit,omitempty"`
}

// SearchDiscussionsInput is the input for semmem_search_discussions tool
type SearchDiscussionsInput struct {
	Query    string `json:"query,omitempty"`
	Category string `json:"category,omitempty"`
	Answered *bool  `json:"answered,omitempty"`
	Limit    int    `json:"limit,omitempty"`
}

// SearchPRsInput is the input for semmem_search_prs tool
type SearchPRsInput struct {
	Query  string `json:"query,omitempty"`
	State  string `json:"state,omitempty"`
	Author string `json:"author,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}

// TraceWorkflowInput is the input for semmem_trace_workflow tool
type TraceWorkflowInput struct {
	EntityID string `json:"entity_id"`
	MaxDepth int    `json:"max_depth,omitempty"`
}

// GetIssue retrieves an issue by number with optional relationships
func (s *Server) GetIssue(ctx context.Context, input GetIssueInput) (map[string]interface{}, error) {
	query := s.buildIssueQuery(input)
	variables := map[string]interface{}{
		"number": input.Number,
	}

	var response struct {
		Issue map[string]interface{} `json:"issue"`
	}

	if err := s.graphqlClient.QueryResult(ctx, query, variables, &response); err != nil {
		return nil, errors.WrapTransient(err, "MCPTools", "GetIssue", "query issue from GraphQL")
	}

	if response.Issue == nil {
		return nil, errors.WrapInvalid(fmt.Errorf("not found"), "MCPTools", "GetIssue", fmt.Sprintf("issue #%d not found", input.Number))
	}

	return response.Issue, nil
}

// buildIssueQuery constructs a GraphQL query for fetching an issue
func (s *Server) buildIssueQuery(input GetIssueInput) string {
	var query strings.Builder

	query.WriteString(`
		query GetIssue($number: Int!) {
			issue(number: $number) {
				id
				number
				title
				state
				labels
				assignees
				author
				createdAt
				updatedAt
				closedAt
				githubUrl
				body
	`)

	if input.IncludeImplements {
		query.WriteString(`
				implements {
					id
					title
					status
					version
				}
		`)
	}

	if input.IncludeFixedBy {
		query.WriteString(`
				fixedBy {
					id
					number
					title
					state
					author
				}
		`)
	}

	if input.IncludeDiscussions {
		query.WriteString(`
				discussedIn {
					id
					number
					title
					category
					answered
				}
		`)
	}

	query.WriteString(`
			}
		}
	`)

	return query.String()
}

// GetDiscussion retrieves a discussion by number with optional relationships
func (s *Server) GetDiscussion(ctx context.Context, input GetDiscussionInput) (map[string]interface{}, error) {
	query := s.buildDiscussionQuery(input)
	variables := map[string]interface{}{
		"number": input.Number,
	}

	var response struct {
		Discussion map[string]interface{} `json:"discussion"`
	}

	if err := s.graphqlClient.QueryResult(ctx, query, variables, &response); err != nil {
		return nil, errors.WrapTransient(err, "MCPTools", "GetDiscussion", "query discussion from GraphQL")
	}

	if response.Discussion == nil {
		return nil, errors.WrapInvalid(fmt.Errorf("not found"), "MCPTools", "GetDiscussion", fmt.Sprintf("discussion #%d not found", input.Number))
	}

	return response.Discussion, nil
}

// buildDiscussionQuery constructs a GraphQL query for fetching a discussion
func (s *Server) buildDiscussionQuery(input GetDiscussionInput) string {
	var query strings.Builder

	query.WriteString(`
		query GetDiscussion($number: Int!) {
			discussion(number: $number) {
				id
				number
				title
				category
				answered
				author
				createdAt
				updatedAt
				githubUrl
				body
	`)

	if input.IncludeComments {
		query.WriteString(`
				comments {
					id
					author
					createdAt
					isAnswer
					body
					githubUrl
				}
				answer {
					id
					author
					body
				}
		`)
	}

	if input.IncludeReferences {
		query.WriteString(`
				references {
					id
					title
					status
				}
		`)
	}

	if input.IncludeIssues {
		query.WriteString(`
				relatedIssues {
					id
					number
					title
					state
				}
		`)
	}

	query.WriteString(`
			}
		}
	`)

	return query.String()
}

// GetPR retrieves a pull request by number with optional relationships
func (s *Server) GetPR(ctx context.Context, input GetPRInput) (map[string]interface{}, error) {
	query := s.buildPRQuery(input)
	variables := map[string]interface{}{
		"number": input.Number,
	}

	var response struct {
		PullRequest map[string]interface{} `json:"pullRequest"`
	}

	if err := s.graphqlClient.QueryResult(ctx, query, variables, &response); err != nil {
		return nil, errors.WrapTransient(err, "MCPTools", "GetPullRequest", "query PR from GraphQL")
	}

	if response.PullRequest == nil {
		return nil, errors.WrapInvalid(fmt.Errorf("not found"), "MCPTools", "GetPullRequest", fmt.Sprintf("pull request #%d not found", input.Number))
	}

	return response.PullRequest, nil
}

// buildPRQuery constructs a GraphQL query for fetching a pull request
func (s *Server) buildPRQuery(input GetPRInput) string {
	var query strings.Builder

	query.WriteString(`
		query GetPR($number: Int!) {
			pullRequest(number: $number) {
				id
				number
				title
				state
				isDraft
				author
				baseBranch
				headBranch
				labels
				createdAt
				updatedAt
				mergedAt
				mergedBy
				githubUrl
				additions
				deletions
				filesChanged
				approvalCount
				body
	`)

	if input.IncludeReviews {
		query.WriteString(`
				reviews {
					id
					author
					state
					createdAt
					body
					githubUrl
				}
		`)
	}

	if input.IncludeImplements {
		query.WriteString(`
				implements {
					id
					title
					status
					version
				}
		`)
	}

	if input.IncludeFixes {
		query.WriteString(`
				fixes {
					id
					number
					title
					state
				}
		`)
	}

	if input.IncludeDiscussions {
		query.WriteString(`
				discussedIn {
					id
					number
					title
					category
				}
		`)
	}

	query.WriteString(`
			}
		}
	`)

	return query.String()
}

// SearchIssues searches for issues with filters
func (s *Server) SearchIssues(ctx context.Context, input SearchIssuesInput) ([]map[string]interface{}, error) {
	if input.Limit == 0 {
		input.Limit = s.config.MaxSearchResults
	}

	// If query is provided, use semantic search
	if input.Query != "" {
		query := `
			query SearchIssues($query: String!, $limit: Int!) {
				searchIssues(query: $query, limit: $limit) {
					id
					number
					title
					state
					labels
					author
					githubUrl
				}
			}
		`
		variables := map[string]interface{}{
			"query": input.Query,
			"limit": input.Limit,
		}

		var response struct {
			SearchIssues []map[string]interface{} `json:"searchIssues"`
		}

		if err := s.graphqlClient.QueryResult(ctx, query, variables, &response); err != nil {
			return nil, errors.WrapTransient(err, "MCPTools", "SearchIssues", "search issues via GraphQL")
		}

		return response.SearchIssues, nil
	}

	// Otherwise use filtered list query
	query := `
		query ListIssues($state: String, $labels: [String!], $assignee: String, $limit: Int!) {
			issues(state: $state, labels: $labels, assignee: $assignee, limit: $limit) {
				id
				number
				title
				state
				labels
				author
				githubUrl
			}
		}
	`
	variables := map[string]interface{}{
		"limit": input.Limit,
	}
	if input.State != "" {
		variables["state"] = input.State
	}
	if len(input.Labels) > 0 {
		variables["labels"] = input.Labels
	}
	if input.Assignee != "" {
		variables["assignee"] = input.Assignee
	}

	var response struct {
		Issues []map[string]interface{} `json:"issues"`
	}

	if err := s.graphqlClient.QueryResult(ctx, query, variables, &response); err != nil {
		return nil, errors.WrapTransient(err, "MCPTools", "ListIssues", "list issues via GraphQL")
	}

	return response.Issues, nil
}

// SearchDiscussions searches for discussions with filters
func (s *Server) SearchDiscussions(ctx context.Context, input SearchDiscussionsInput) ([]map[string]interface{}, error) {
	if input.Limit == 0 {
		input.Limit = s.config.MaxSearchResults
	}

	// If query is provided, use semantic search
	if input.Query != "" {
		query := `
			query SearchDiscussions($query: String!, $limit: Int!) {
				searchDiscussions(query: $query, limit: $limit) {
					id
					number
					title
					category
					answered
					author
					githubUrl
				}
			}
		`
		variables := map[string]interface{}{
			"query": input.Query,
			"limit": input.Limit,
		}

		var response struct {
			SearchDiscussions []map[string]interface{} `json:"searchDiscussions"`
		}

		if err := s.graphqlClient.QueryResult(ctx, query, variables, &response); err != nil {
			return nil, errors.WrapTransient(err, "MCPTools", "SearchDiscussions", "search discussions via GraphQL")
		}

		return response.SearchDiscussions, nil
	}

	// Otherwise use filtered list query
	query := `
		query ListDiscussions($category: String, $answered: Boolean, $limit: Int!) {
			discussions(category: $category, answered: $answered, limit: $limit) {
				id
				number
				title
				category
				answered
				author
				githubUrl
			}
		}
	`
	variables := map[string]interface{}{
		"limit": input.Limit,
	}
	if input.Category != "" {
		variables["category"] = input.Category
	}
	if input.Answered != nil {
		variables["answered"] = *input.Answered
	}

	var response struct {
		Discussions []map[string]interface{} `json:"discussions"`
	}

	if err := s.graphqlClient.QueryResult(ctx, query, variables, &response); err != nil {
		return nil, errors.WrapTransient(err, "MCPTools", "ListDiscussions", "list discussions via GraphQL")
	}

	return response.Discussions, nil
}

// SearchPRs searches for pull requests with filters
func (s *Server) SearchPRs(ctx context.Context, input SearchPRsInput) ([]map[string]interface{}, error) {
	if input.Limit == 0 {
		input.Limit = s.config.MaxSearchResults
	}

	// If query is provided, use semantic search
	if input.Query != "" {
		query := `
			query SearchPRs($query: String!, $limit: Int!) {
				searchPullRequests(query: $query, limit: $limit) {
					id
					number
					title
					state
					isDraft
					author
					githubUrl
					approvalCount
				}
			}
		`
		variables := map[string]interface{}{
			"query": input.Query,
			"limit": input.Limit,
		}

		var response struct {
			SearchPullRequests []map[string]interface{} `json:"searchPullRequests"`
		}

		if err := s.graphqlClient.QueryResult(ctx, query, variables, &response); err != nil {
			return nil, errors.WrapTransient(err, "MCPTools", "SearchPullRequests", "search PRs via GraphQL")
		}

		return response.SearchPullRequests, nil
	}

	// Otherwise use filtered list query
	query := `
		query ListPRs($state: String, $author: String, $limit: Int!) {
			pullRequests(state: $state, author: $author, limit: $limit) {
				id
				number
				title
				state
				isDraft
				author
				githubUrl
				approvalCount
			}
		}
	`
	variables := map[string]interface{}{
		"limit": input.Limit,
	}
	if input.State != "" {
		variables["state"] = input.State
	}
	if input.Author != "" {
		variables["author"] = input.Author
	}

	var response struct {
		PullRequests []map[string]interface{} `json:"pullRequests"`
	}

	if err := s.graphqlClient.QueryResult(ctx, query, variables, &response); err != nil {
		return nil, errors.WrapTransient(err, "MCPTools", "ListPullRequests", "list PRs via GraphQL")
	}

	return response.PullRequests, nil
}

// TraceWorkflow traces the complete workflow for an entity (spec → discussion → issue → PR)
func (s *Server) TraceWorkflow(ctx context.Context, input TraceWorkflowInput) (map[string]interface{}, error) {
	if input.MaxDepth == 0 {
		input.MaxDepth = s.config.MaxRelationshipDepth
	}

	// Get the entity to determine its type
	entityQuery := `
		query GetEntity($id: ID!) {
			entity(id: $id) {
				... on Spec {
					id
					title
					status
					implementedBy {
						id
						number
						title
						state
					}
					discussedIn {
						id
						number
						title
						category
					}
				}
				... on Issue {
					id
					number
					title
					state
					implements {
						id
						title
					}
					fixedBy {
						id
						number
						title
					}
					discussedIn {
						id
						number
						title
					}
				}
				... on Discussion {
					id
					number
					title
					category
					references {
						id
						title
					}
					relatedIssues {
						id
						number
						title
					}
				}
				... on PullRequest {
					id
					number
					title
					state
					implements {
						id
						title
					}
					fixes {
						id
						number
						title
					}
					discussedIn {
						id
						number
						title
					}
				}
			}
		}
	`

	variables := map[string]interface{}{
		"id": input.EntityID,
	}

	var response struct {
		Entity map[string]interface{} `json:"entity"`
	}

	if err := s.graphqlClient.QueryResult(ctx, entityQuery, variables, &response); err != nil {
		return nil, errors.WrapTransient(err, "MCPTools", "GetEntity", "query entity from GraphQL")
	}

	if response.Entity == nil {
		return nil, errors.WrapInvalid(fmt.Errorf("not found"), "MCPTools", "GetEntity", fmt.Sprintf("entity %s not found", input.EntityID))
	}

	// Return the entity with all its relationships
	return map[string]interface{}{
		"entity":        response.Entity,
		"trace_depth":   1, // Could expand this in the future
		"relationships": s.extractRelationships(response.Entity),
	}, nil
}

// extractRelationships extracts relationship counts from an entity
func (s *Server) extractRelationships(entity map[string]interface{}) map[string]int {
	relationships := make(map[string]int)

	// Count various relationship types
	if implements, ok := entity["implements"].([]interface{}); ok {
		relationships["implements"] = len(implements)
	}
	if implementedBy, ok := entity["implementedBy"].([]interface{}); ok {
		relationships["implementedBy"] = len(implementedBy)
	}
	if fixedBy, ok := entity["fixedBy"].([]interface{}); ok {
		relationships["fixedBy"] = len(fixedBy)
	}
	if fixes, ok := entity["fixes"].([]interface{}); ok {
		relationships["fixes"] = len(fixes)
	}
	if discussedIn, ok := entity["discussedIn"].([]interface{}); ok {
		relationships["discussedIn"] = len(discussedIn)
	}
	if references, ok := entity["references"].([]interface{}); ok {
		relationships["references"] = len(references)
	}
	if relatedIssues, ok := entity["relatedIssues"].([]interface{}); ok {
		relationships["relatedIssues"] = len(relatedIssues)
	}
	if reviews, ok := entity["reviews"].([]interface{}); ok {
		relationships["reviews"] = len(reviews)
	}

	return relationships
}

// Decision tool input types

// GetDecisionInput is the input for semmem_get_decision tool
type GetDecisionInput struct {
	DecisionID         string `json:"decision_id"`
	IncludeImpacts     bool   `json:"include_impacts,omitempty"`
	IncludeSupersedes  bool   `json:"include_supersedes,omitempty"`
	IncludeDiscussions bool   `json:"include_discussions,omitempty"`
	IncludeImplemented bool   `json:"include_implemented,omitempty"`
}

// SearchDecisionsInput is the input for semmem_search_decisions tool
type SearchDecisionsInput struct {
	Query    string `json:"query,omitempty"`
	Status   string `json:"status,omitempty"`
	Category string `json:"category,omitempty"`
	Limit    int    `json:"limit,omitempty"`
}

// FindImpactingDecisionsInput is the input for semmem_find_impacting_decisions tool
type FindImpactingDecisionsInput struct {
	EntityID string `json:"entity_id"`
}

// ExplainDecisionInput is the input for semmem_explain_decision tool
type ExplainDecisionInput struct {
	Topic string `json:"topic"`
}

// DecisionEvolutionInput is the input for semmem_decision_evolution tool
type DecisionEvolutionInput struct {
	DecisionID string `json:"decision_id"`
}

// GetDecision retrieves a decision by ID with optional relationships
func (s *Server) GetDecision(ctx context.Context, input GetDecisionInput) (map[string]interface{}, error) {
	query := s.buildDecisionQuery(input)
	variables := map[string]interface{}{
		"id": input.DecisionID,
	}

	var response struct {
		Decision map[string]interface{} `json:"decision"`
	}

	if err := s.graphqlClient.QueryResult(ctx, query, variables, &response); err != nil {
		return nil, errors.WrapTransient(err, "MCPTools", "GetDecision", "query decision from GraphQL")
	}

	if response.Decision == nil {
		return nil, fmt.Errorf("decision %s not found", input.DecisionID)
	}

	return response.Decision, nil
}

// buildDecisionQuery constructs a GraphQL query for fetching a decision
func (s *Server) buildDecisionQuery(input GetDecisionInput) string {
	var query strings.Builder

	query.WriteString(`
		query GetDecision($id: ID!) {
			decision(id: $id) {
				id
				title
				decision
				rationale
				status
				date
				context
				problem
				consequences {
					positive
					negative
					neutral
				}
				decisionMakers
				consulted
				informed
				filePath
				lastModified
	`)

	if input.IncludeImpacts {
		query.WriteString(`
				impacts {
					id
					title
					status
					version
				}
				references {
					id
					number
					title
					state
				}
		`)
	}

	if input.IncludeSupersedes {
		query.WriteString(`
				supersedes {
					id
					title
					status
					date
				}
				supersededBy {
					id
					title
					status
					date
				}
		`)
	}

	if input.IncludeDiscussions {
		query.WriteString(`
				discussedIn {
					id
					number
					title
					category
				}
		`)
	}

	if input.IncludeImplemented {
		query.WriteString(`
				implementedBy {
					id
					number
					title
					state
					mergedAt
				}
		`)
	}

	query.WriteString(`
			}
		}
	`)

	return query.String()
}

// SearchDecisions searches for decisions with filters
func (s *Server) SearchDecisions(ctx context.Context, input SearchDecisionsInput) ([]map[string]interface{}, error) {
	if input.Limit == 0 {
		input.Limit = s.config.MaxSearchResults
	}

	// If query is provided, use semantic search
	if input.Query != "" {
		query := `
			query SearchDecisions($query: String!, $limit: Int!) {
				searchDecisions(query: $query, limit: $limit) {
					id
					title
					decision
					rationale
					status
					date
					filePath
				}
			}
		`
		variables := map[string]interface{}{
			"query": input.Query,
			"limit": input.Limit,
		}

		var response struct {
			SearchDecisions []map[string]interface{} `json:"searchDecisions"`
		}

		if err := s.graphqlClient.QueryResult(ctx, query, variables, &response); err != nil {
			return nil, fmt.Errorf("failed to search decisions: %w", err)
		}

		return response.SearchDecisions, nil
	}

	// Otherwise use filtered list query
	query := `
		query ListDecisions($status: DecisionStatus, $limit: Int!) {
			decisions(status: $status, limit: $limit) {
				id
				title
				decision
				rationale
				status
				date
				filePath
			}
		}
	`
	variables := map[string]interface{}{
		"limit": input.Limit,
	}
	if input.Status != "" {
		variables["status"] = input.Status
	}

	var response struct {
		Decisions []map[string]interface{} `json:"decisions"`
	}

	if err := s.graphqlClient.QueryResult(ctx, query, variables, &response); err != nil {
		return nil, fmt.Errorf("failed to list decisions: %w", err)
	}

	return response.Decisions, nil
}

// FindImpactingDecisions finds decisions that impact a specific entity
func (s *Server) FindImpactingDecisions(ctx context.Context, input FindImpactingDecisionsInput) (map[string]interface{}, error) {
	query := `
		query FindImpactingDecisions($entityId: ID!) {
			decisionsImpacting(entityId: $entityId) {
				id
				title
				decision
				rationale
				status
				date
				consequences {
					positive
					negative
					neutral
				}
				impacts {
					id
					title
				}
			}
			entity(id: $entityId) {
				... on Spec {
					id
					title
					status
				}
				... on Doc {
					id
					title
				}
			}
		}
	`

	variables := map[string]interface{}{
		"entityId": input.EntityID,
	}

	var response struct {
		DecisionsImpacting []map[string]interface{} `json:"decisionsImpacting"`
		Entity             map[string]interface{}   `json:"entity"`
	}

	if err := s.graphqlClient.QueryResult(ctx, query, variables, &response); err != nil {
		return nil, fmt.Errorf("failed to find impacting decisions: %w", err)
	}

	return map[string]interface{}{
		"entity":    response.Entity,
		"decisions": response.DecisionsImpacting,
		"count":     len(response.DecisionsImpacting),
	}, nil
}

// ExplainDecision explains an architectural choice by searching for relevant decisions
func (s *Server) ExplainDecision(ctx context.Context, input ExplainDecisionInput) (map[string]interface{}, error) {
	// Search for decisions matching the topic
	searchQuery := `
		query SearchDecisions($query: String!, $limit: Int!) {
			searchDecisions(query: $query, limit: $limit) {
				id
				title
				decision
				rationale
				status
				date
				context
				problem
				consequences {
					positive
					negative
					neutral
				}
				decisionMakers
				impacts {
					id
					title
				}
				supersedes {
					id
					title
				}
				supersededBy {
					id
					title
					status
				}
			}
		}
	`

	variables := map[string]interface{}{
		"query": input.Topic,
		"limit": 5, // Return top 5 relevant decisions
	}

	var response struct {
		SearchDecisions []map[string]interface{} `json:"searchDecisions"`
	}

	if err := s.graphqlClient.QueryResult(ctx, searchQuery, variables, &response); err != nil {
		return nil, fmt.Errorf("failed to search decisions: %w", err)
	}

	if len(response.SearchDecisions) == 0 {
		return map[string]interface{}{
			"topic":     input.Topic,
			"found":     false,
			"decisions": []map[string]interface{}{},
		}, nil
	}

	// Return the most relevant decision with full context
	primaryDecision := response.SearchDecisions[0]
	return map[string]interface{}{
		"topic":             input.Topic,
		"found":             true,
		"decision":          primaryDecision,
		"related_decisions": response.SearchDecisions[1:],
		"total_found":       len(response.SearchDecisions),
	}, nil
}

// DecisionEvolution retrieves the full evolution chain of a decision
func (s *Server) DecisionEvolution(ctx context.Context, input DecisionEvolutionInput) (map[string]interface{}, error) {
	query := `
		query DecisionEvolution($id: ID!) {
			decisionEvolution(id: $id) {
				id
				title
				decision
				rationale
				status
				date
				filePath
				supersedes {
					id
					title
					status
				}
				supersededBy {
					id
					title
					status
				}
			}
			decision(id: $id) {
				id
				title
				status
				date
			}
		}
	`

	variables := map[string]interface{}{
		"id": input.DecisionID,
	}

	var response struct {
		DecisionEvolution []map[string]interface{} `json:"decisionEvolution"`
		Decision          map[string]interface{}   `json:"decision"`
	}

	if err := s.graphqlClient.QueryResult(ctx, query, variables, &response); err != nil {
		return nil, fmt.Errorf("failed to query decision evolution: %w", err)
	}

	if response.Decision == nil {
		return nil, fmt.Errorf("decision %s not found", input.DecisionID)
	}

	return map[string]interface{}{
		"current":         response.Decision,
		"evolution_chain": response.DecisionEvolution,
		"chain_length":    len(response.DecisionEvolution),
	}, nil
}

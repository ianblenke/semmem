package mcp

import (
	"context"
	"fmt"
	"sync"

	"github.com/c360/semstreams/errors"
)

// ToolHandler is a function that handles a tool call
type ToolHandler func(ctx context.Context, args map[string]interface{}) (*ToolsCallResponse, error)

// ToolRegistry manages tool registration and invocation
type ToolRegistry struct {
	tools   map[string]ToolDefinition
	handler map[string]ToolHandler
	mu      sync.RWMutex
}

// NewToolRegistry creates a new tool registry
func NewToolRegistry() *ToolRegistry {
	return &ToolRegistry{
		tools:   make(map[string]ToolDefinition),
		handler: make(map[string]ToolHandler),
	}
}

// Register registers a tool with its definition and handler
func (r *ToolRegistry) Register(tool ToolDefinition, handler ToolHandler) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if tool.Name == "" {
		return errors.WrapInvalid(fmt.Errorf("empty tool name"), "ToolRegistry", "Register", "validate tool")
	}

	if handler == nil {
		return errors.WrapInvalid(fmt.Errorf("nil handler"), "ToolRegistry", "Register", "validate handler")
	}

	if _, exists := r.tools[tool.Name]; exists {
		return errors.WrapInvalid(fmt.Errorf("tool already registered: %s", tool.Name), "ToolRegistry", "Register", "check duplicate")
	}

	r.tools[tool.Name] = tool
	r.handler[tool.Name] = handler

	return nil
}

// GetTools returns all registered tool definitions
func (r *ToolRegistry) GetTools() []ToolDefinition {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tools := make([]ToolDefinition, 0, len(r.tools))
	for _, tool := range r.tools {
		tools = append(tools, tool)
	}

	return tools
}

// Call invokes a tool by name with the given arguments
func (r *ToolRegistry) Call(ctx context.Context, name string, args map[string]interface{}) (*ToolsCallResponse, error) {
	r.mu.RLock()
	handler, exists := r.handler[name]
	r.mu.RUnlock()

	if !exists {
		return nil, errors.WrapInvalid(fmt.Errorf("tool not found: %s", name), "ToolRegistry", "Call", "lookup tool")
	}

	// Execute the handler
	result, err := handler(ctx, args)
	if err != nil {
		return nil, errors.WrapTransient(err, "ToolRegistry", "Call", fmt.Sprintf("execute tool %s", name))
	}

	return result, nil
}

// RegisterTools registers all SemMem MCP tools
func (s *Server) RegisterTools() error {
	registry := NewToolRegistry()

	// Register GetEntity tool
	if err := registry.Register(ToolDefinition{
		Name:        "semmem_get_entity",
		Description: "Retrieve any entity by ID (spec, doc, issue, PR, discussion, decision)",
		InputSchema: &ToolInputSchema{
			Type: "object",
			Properties: map[string]PropertySchema{
				"id": {
					Type:        "string",
					Description: "Entity ID (e.g., 'spec:001', 'issue:42', 'org.semmem.doc.README.md')",
				},
			},
			Required: []string{"id"},
		},
	}, s.handleGetEntity); err != nil {
		return err
	}

	// Register GetSpec tool
	if err := registry.Register(ToolDefinition{
		Name:        "semmem_get_spec",
		Description: "Retrieve a specification by ID with all relationships (dependencies, docs, issues, decisions)",
		InputSchema: &ToolInputSchema{
			Type: "object",
			Properties: map[string]PropertySchema{
				"id": {
					Type:        "string",
					Description: "Specification ID (e.g., 'spec:001', 'spec:api-design')",
				},
			},
			Required: []string{"id"},
		},
	}, s.handleGetSpec); err != nil {
		return err
	}

	// Register GetIssue tool
	if err := registry.Register(ToolDefinition{
		Name:        "semmem_get_issue",
		Description: "Retrieve a GitHub issue by number with relationships (implements specs, fixed by PRs, discussed in)",
		InputSchema: &ToolInputSchema{
			Type: "object",
			Properties: map[string]PropertySchema{
				"number": {
					Type:        "number",
					Description: "GitHub issue number",
				},
			},
			Required: []string{"number"},
		},
	}, s.handleGetIssue); err != nil {
		return err
	}

	// Register ListSpecs tool
	if err := registry.Register(ToolDefinition{
		Name:        "semmem_list_specs",
		Description: "List specifications with optional filters (status, category)",
		InputSchema: &ToolInputSchema{
			Type: "object",
			Properties: map[string]PropertySchema{
				"status": {
					Type:        "string",
					Description: "Filter by status (draft, review, approved, deprecated)",
				},
				"category": {
					Type:        "string",
					Description: "Filter by category",
				},
				"limit": {
					Type:        "number",
					Description: "Maximum results to return (default: 50)",
				},
			},
		},
	}, s.handleListSpecs); err != nil {
		return err
	}

	// Register ListIssues tool
	if err := registry.Register(ToolDefinition{
		Name:        "semmem_list_issues",
		Description: "List GitHub issues with optional filters (state, assignee, labels)",
		InputSchema: &ToolInputSchema{
			Type: "object",
			Properties: map[string]PropertySchema{
				"state": {
					Type:        "string",
					Description: "Filter by state (open, closed, all)",
				},
				"assignee": {
					Type:        "string",
					Description: "Filter by assignee username",
				},
				"labels": {
					Type:        "array",
					Description: "Filter by labels (array of label names)",
				},
				"limit": {
					Type:        "number",
					Description: "Maximum results to return (default: 50)",
				},
			},
		},
	}, s.handleListIssues); err != nil {
		return err
	}

	// Register SearchEntities tool
	if err := registry.Register(ToolDefinition{
		Name:        "semmem_search_entities",
		Description: "Search across all entity types (specs, docs, issues, PRs, discussions, decisions)",
		InputSchema: &ToolInputSchema{
			Type: "object",
			Properties: map[string]PropertySchema{
				"query": {
					Type:        "string",
					Description: "Search query text",
				},
				"types": {
					Type:        "array",
					Description: "Filter by entity types (e.g., ['spec', 'issue', 'doc'])",
				},
				"limit": {
					Type:        "number",
					Description: "Maximum results to return (default: 20)",
				},
			},
			Required: []string{"query"},
		},
	}, s.handleSearchEntities); err != nil {
		return err
	}

	// Register TraceWorkflow tool
	if err := registry.Register(ToolDefinition{
		Name:        "semmem_trace_workflow",
		Description: "Trace entity relationships to visualize workflow (spec → issue → PR → decision)",
		InputSchema: &ToolInputSchema{
			Type: "object",
			Properties: map[string]PropertySchema{
				"entity_id": {
					Type:        "string",
					Description: "Starting entity ID",
				},
				"max_depth": {
					Type:        "number",
					Description: "Maximum traversal depth (default: 3)",
				},
			},
			Required: []string{"entity_id"},
		},
	}, s.handleTraceWorkflow); err != nil {
		return err
	}

	s.toolRegistry = registry
	s.logger.Info("Registered MCP tools", "count", len(registry.tools))

	return nil
}

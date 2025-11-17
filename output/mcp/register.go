package mcp

import (
	"encoding/json"

	"github.com/c360/semstreams/component"

	"github.com/c360/semstreams/errors"
)

// Register registers the MCP server component with the provided registry
func Register(registry *component.Registry) error {
	schema := component.ConfigSchema{
		Properties: map[string]component.PropertySchema{
			"transport": {
				Type:        "string",
				Description: "MCP transport protocol (stdio)",
				Default:     "stdio",
			},
			"cache_ttl": {
				Type:        "string",
				Description: "Cache TTL for entity lookups",
				Default:     "5m",
			},
			"enable_semantic_search": {
				Type:        "bool",
				Description: "Enable semantic search via IndexEngine",
				Default:     true,
			},
			"enable_graph_queries": {
				Type:        "bool",
				Description: "Enable graph traversal queries",
				Default:     true,
			},
		},
		Required: []string{},
	}

	return registry.RegisterWithConfig(component.RegistrationConfig{
		Name:        "mcp",
		Factory:     CreateServer,
		Schema:      schema,
		Type:        "output",
		Protocol:    "stdio",
		Domain:      "semmem",
		Description: "Model Context Protocol server for AI agent integration (scaffold)",
		Version:     "0.1.0",
	})
}

// CreateServer is the factory function for creating MCP server instances
func CreateServer(rawConfig json.RawMessage, deps component.Dependencies) (component.Discoverable, error) {
	// Parse configuration
	cfg, err := SafeUnmarshal(rawConfig)
	if err != nil {
		return nil, errors.WrapInvalid(err, "Server", "NewServer", "parse config")
	}

	// Create component dependencies
	compDeps := ComponentDependencies{
		NATSClient: deps.NATSClient,
		Logger:     deps.GetLogger(),
	}

	// Create and return MCP server
	return NewServer(cfg, compDeps)
}

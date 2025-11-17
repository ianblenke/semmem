package graphql

import (
	"encoding/json"

	"github.com/c360/semstreams/component"
	"github.com/c360/semstreams/errors"
)

// Register registers the GraphQL server component with the provided registry
func Register(registry *component.Registry) error {
	schema := component.ConfigSchema{
		Properties: map[string]component.PropertySchema{
			"http_port": {
				Type:        "int",
				Description: "HTTP port to serve on",
				Default:     8090,
			},
			"path": {
				Type:        "string",
				Description: "GraphQL endpoint path",
				Default:     "/graphql",
			},
			"playground": {
				Type:        "bool",
				Description: "Enable GraphQL Playground UI",
				Default:     true,
			},
			"enable_subscriptions": {
				Type:        "bool",
				Description: "Enable GraphQL subscriptions",
				Default:     true,
			},
			"max_query_depth": {
				Type:        "int",
				Description: "Maximum query nesting depth",
				Default:     10,
			},
			"max_query_complexity": {
				Type:        "int",
				Description: "Maximum query complexity score",
				Default:     1000,
			},
		},
		Required: []string{},
	}

	return registry.RegisterWithConfig(component.RegistrationConfig{
		Name:        "graphql",
		Factory:     CreateServer,
		Schema:      schema,
		Type:        "output",
		Protocol:    "http",
		Domain:      "semmem",
		Description: "GraphQL server for token-efficient AI agent queries",
		Version:     "1.0.0",
	})
}

// CreateServer is the factory function for creating GraphQL server instances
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

	// Create and return GraphQL server
	return NewServer(cfg, compDeps)
}

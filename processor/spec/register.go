package spec

import (
	"encoding/json"

	"github.com/c360/semstreams/component"

	"github.com/c360/semstreams/errors"
)

// Register registers the Processor component with the provided registry
func Register(registry *component.Registry) error {
	schema := component.ConfigSchema{
		Properties: map[string]component.PropertySchema{
			"extract_sections": {
				Type:        "bool",
				Description: "Extract sections from markdown",
				Default:     true,
			},
			"parse_frontmatter": {
				Type:        "bool",
				Description: "Parse YAML frontmatter",
				Default:     true,
			},
			"detect_references": {
				Type:        "bool",
				Description: "Detect cross-references in content",
				Default:     true,
			},
			"store_content": {
				Type:        "bool",
				Description: "Store full content in ObjectStore",
				Default:     true,
			},
		},
		Required: []string{},
	}

	return registry.RegisterWithConfig(component.RegistrationConfig{
		Name:        "spec",
		Factory:     CreateProcessor,
		Schema:      schema,
		Type:        "processor",
		Protocol:    "markdown",
		Domain:      "semmem",
		Description: "Parses specification markdown files and extracts semantic entities",
		Version:     "1.0.0",
	})
}

// CreateProcessor is the factory function for creating Processor instances
func CreateProcessor(rawConfig json.RawMessage, deps component.Dependencies) (component.Discoverable, error) {
	// Parse configuration
	cfg, err := SafeUnmarshal(rawConfig)
	if err != nil {
		return nil, errors.WrapInvalid(err, "Processor", "NewFromConfig", "parse config")
	}

	// Map platform dependencies to component dependencies
	compDeps := ComponentDependencies{
		NATSClient: deps.NATSClient,
		Logger:     deps.GetLogger(),
	}

	// Create and return Processor
	return NewProcessor(cfg, compDeps)
}

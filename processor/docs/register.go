package docs

import (
	"encoding/json"

	"github.com/c360/semstreams/component"
	"github.com/c360/semstreams/errors"
)

// Register registers the Processor component with the provided registry
func Register(registry *component.Registry) error {
	schema := component.ConfigSchema{
		Properties: map[string]component.PropertySchema{
			"extract_code_blocks": {
				Type:        "bool",
				Description: "Extract code blocks from markdown",
				Default:     true,
			},
			"link_detection": {
				Type:        "bool",
				Description: "Enable link and reference detection",
				Default:     true,
			},
			"parse_frontmatter": {
				Type:        "bool",
				Description: "Parse YAML frontmatter",
				Default:     true,
			},
		},
		Required: []string{},
	}

	return registry.RegisterWithConfig(component.RegistrationConfig{
		Name:        "docs",
		Factory:     CreateProcessor,
		Schema:      schema,
		Type:        "processor",
		Protocol:    "markdown",
		Domain:      "semmem",
		Description: "Parses documentation markdown files and extracts semantic entities",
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
	componentDeps := ComponentDependencies{
		NATSClient: deps.NATSClient,
		Logger:     deps.GetLogger(),
	}

	// Create and return Processor
	return NewProcessor(cfg, componentDeps)
}

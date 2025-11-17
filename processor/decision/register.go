package decision

import (
	"encoding/json"
	"fmt"

	"github.com/c360/semstreams/component"
)

// Register registers the Processor component with the provided registry
func Register(registry *component.Registry) error {
	schema := component.ConfigSchema{
		Properties: map[string]component.PropertySchema{
			"input_subject": {
				Type:        "string",
				Description: "NATS subject for file events",
				Default:     "semmem.file_events.decisions",
			},
			"output_subject": {
				Type:        "string",
				Description: "NATS subject for entity states",
				Default:     "semmem.entities.decisions",
			},
			"decision_prefix": {
				Type:        "string",
				Description: "IRI prefix for decision entities",
				Default:     "org.semmem.docs.decisions",
			},
			"detect_spec_refs": {
				Type:        "bool",
				Description: "Detect spec references",
				Default:     true,
			},
			"detect_issue_refs": {
				Type:        "bool",
				Description: "Detect issue references",
				Default:     true,
			},
			"detect_discussion_refs": {
				Type:        "bool",
				Description: "Detect discussion references",
				Default:     true,
			},
			"detect_pr_refs": {
				Type:        "bool",
				Description: "Detect PR references",
				Default:     true,
			},
			"detect_supersedes": {
				Type:        "bool",
				Description: "Detect supersedes relationships",
				Default:     true,
			},
		},
		Required: []string{"input_subject", "output_subject"},
	}

	return registry.RegisterWithConfig(component.RegistrationConfig{
		Name:        "decision",
		Factory:     CreateProcessor,
		Schema:      schema,
		Type:        "processor",
		Protocol:    "markdown",
		Domain:      "semmem",
		Description: "Processes architectural decision records (ADRs) and creates semantic entities",
		Version:     "1.0.0",
	})
}

// CreateProcessor is the factory function for creating Processor instances
func CreateProcessor(rawConfig json.RawMessage, deps component.Dependencies) (component.Discoverable, error) {
	// Parse configuration
	var cfg Config
	if rawConfig != nil {
		if err := json.Unmarshal(rawConfig, &cfg); err != nil {
			return nil, fmt.Errorf("failed to parse config: %w", err)
		}
	} else {
		cfg = DefaultConfig()
	}

	// Create component dependencies
	compDeps := ComponentDependencies{
		NATSClient: deps.NATSClient,
		Logger:     deps.GetLogger(),
	}

	// Create and return Processor
	return NewProcessor(cfg, compDeps)
}

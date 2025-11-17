package task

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
				Description: "NATS subject for file events (checklist files)",
				Default:     "semmem.file_events.tasks",
			},
			"output_subject": {
				Type:        "string",
				Description: "NATS subject for task processing events",
				Default:     "semmem.task_events",
			},
			"owner": {
				Type:        "string",
				Description: "GitHub repository owner (e.g., 'c360')",
			},
			"repo": {
				Type:        "string",
				Description: "GitHub repository name (e.g., 'semmem')",
			},
			"github_token": {
				Type:        "string",
				Description: "GitHub access token (can use env var syntax: $GITHUB_TOKEN)",
			},
			"auto_create_issues": {
				Type:        "bool",
				Description: "Automatically create GitHub issues for tasks",
				Default:     false,
			},
			"issue_labels": {
				Type:        "array",
				Description: "Labels to add to all created issues",
				Default:     []string{"spec-kit", "automated"},
			},
			"issue_prefix": {
				Type:        "string",
				Description: "Prefix for issue titles (e.g., '[Spec-Kit]')",
				Default:     "[Spec-Kit]",
			},
			"mapping_kv_bucket": {
				Type:        "string",
				Description: "NATS KV bucket for task→issue mappings",
				Default:     "semmem_task_mappings",
			},
			"spec_paths": {
				Type:        "array",
				Description: "Paths to watch for spec-kit checklists",
				Default:     []string{".specify/specs"},
			},
		},
		Required: []string{"input_subject"},
	}

	return registry.RegisterWithConfig(component.RegistrationConfig{
		Name:        "task_processor",
		Factory:     CreateProcessor,
		Schema:      schema,
		Type:        "processor",
		Protocol:    "markdown",
		Domain:      "semmem",
		Description: "Processes spec-kit task checklists and creates GitHub issues",
		Version:     "1.0.0",
	})
}

// CreateProcessor is the factory function for creating Processor instances
//
// Note: This is a simplified factory for component registry compatibility.
// For full GitHub integration, use NewProcessor directly with proper
// ComponentDependencies (GitHubClient, MappingStore) in your tests/applications.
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

	// Create minimal component dependencies
	// Note: GitHub integration requires manual setup via NewProcessor
	compDeps := ComponentDependencies{
		NATSClient: deps.NATSClient.GetConnection(),
		Logger:     deps.GetLogger(),
		// GitHubClient and MappingStore are nil - must be configured explicitly
	}

	// Create and return Processor
	processor, err := NewProcessor(cfg, compDeps)
	if err != nil {
		return nil, fmt.Errorf("failed to create task processor: %w", err)
	}

	return processor, nil
}

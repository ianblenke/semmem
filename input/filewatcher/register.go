package filewatcher

import (
	"encoding/json"
	"fmt"

	"github.com/c360/semstreams/component"
)

// Register registers the FileWatcher component with the provided registry
func Register(registry *component.Registry) error {
	schema := component.ConfigSchema{
		Properties: map[string]component.PropertySchema{
			"watch_paths": {
				Type:        "array",
				Description: "Directories to monitor for file changes",
			},
			"patterns": {
				Type:        "array",
				Description: "Glob patterns to match files (e.g., *.md)",
			},
			"ignore_patterns": {
				Type:        "array",
				Description: "Glob patterns to ignore",
			},
			"poll_interval": {
				Type:        "string",
				Description: "Polling interval (e.g., 5s)",
				Default:     "5s",
			},
			"debounce_ms": {
				Type:        "int",
				Description: "Milliseconds to debounce rapid changes",
				Default:     500,
			},
			"recursive": {
				Type:        "bool",
				Description: "Watch subdirectories recursively",
				Default:     true,
			},
		},
		Required: []string{"watch_paths", "patterns"},
	}

	return registry.RegisterWithConfig(component.RegistrationConfig{
		Name:        "file_watcher",
		Factory:     CreateFileWatcher,
		Schema:      schema,
		Type:        "input",
		Protocol:    "filesystem",
		Domain:      "semmem",
		Description: "Monitors filesystem directories for file changes",
		Version:     "1.0.0",
	})
}

// CreateFileWatcher is the factory function for creating FileWatcher instances
func CreateFileWatcher(rawConfig json.RawMessage, deps component.Dependencies) (component.Discoverable, error) {
	// Parse configuration
	cfg, err := SafeUnmarshal(rawConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	// Map platform dependencies to component dependencies
	componentDeps := ComponentDependencies{
		NATSClient: deps.NATSClient,
		Logger:     deps.GetLogger(),
	}

	// Create and return FileWatcher
	return NewFileWatcher(cfg, componentDeps)
}

package filewatcher

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"time"
)

// Config holds configuration for the FileWatcher component
type Config struct {
	// Ports configuration (output only for input components)
	Ports PortsConfig `json:"ports"`

	// WatchPaths are the directories to monitor
	WatchPaths []string `json:"watch_paths"`

	// Patterns are glob patterns to match files (e.g., "*.md")
	Patterns []string `json:"patterns"`

	// IgnorePatterns are glob patterns to ignore (e.g., "*.backup", ".git/*")
	IgnorePatterns []string `json:"ignore_patterns,omitempty"`

	// PollInterval is how often to check for file changes (polling fallback)
	PollInterval string `json:"poll_interval,omitempty"`

	// DebounceMs is milliseconds to wait before emitting duplicate events
	DebounceMs int `json:"debounce_ms,omitempty"`

	// Recursive enables watching subdirectories
	Recursive bool `json:"recursive,omitempty"`
}

// PortsConfig defines the output port configuration
type PortsConfig struct {
	Outputs []OutputPort `json:"outputs"`
}

// OutputPort defines a NATS output port configuration
type OutputPort struct {
	Name    string `json:"name"`
	Subject string `json:"subject"`
}

// DefaultConfig returns default configuration for FileWatcher
func DefaultConfig() Config {
	return Config{
		Ports: PortsConfig{
			Outputs: []OutputPort{
				{
					Name:    "file_events",
					Subject: "semmem.raw.files",
				},
			},
		},
		WatchPaths:   []string{"./"},
		Patterns:     []string{"*.md"},
		PollInterval: "5s",
		DebounceMs:   500,
		Recursive:    true,
	}
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if len(c.WatchPaths) == 0 {
		return fmt.Errorf("watch_paths cannot be empty")
	}

	// Validate watch paths exist
	for _, path := range c.WatchPaths {
		absPath, err := filepath.Abs(path)
		if err != nil {
			return fmt.Errorf("invalid watch path %s: %w", path, err)
		}
		_ = absPath // Will be used for actual validation
	}

	if len(c.Patterns) == 0 {
		return fmt.Errorf("patterns cannot be empty")
	}

	// Validate poll interval
	if c.PollInterval != "" {
		_, err := time.ParseDuration(c.PollInterval)
		if err != nil {
			return fmt.Errorf("invalid poll_interval %s: %w", c.PollInterval, err)
		}
	}

	if c.DebounceMs < 0 {
		return fmt.Errorf("debounce_ms cannot be negative")
	}

	// Validate output ports
	if len(c.Ports.Outputs) == 0 {
		return fmt.Errorf("at least one output port required")
	}

	for _, port := range c.Ports.Outputs {
		if port.Subject == "" {
			return fmt.Errorf("output port %s missing subject", port.Name)
		}
	}

	return nil
}

// SafeUnmarshal unmarshals configuration with defaults
func SafeUnmarshal(data []byte) (Config, error) {
	cfg := DefaultConfig()

	if len(data) > 0 {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return cfg, fmt.Errorf("failed to unmarshal config: %w", err)
		}
	}

	if err := cfg.Validate(); err != nil {
		return cfg, fmt.Errorf("invalid config: %w", err)
	}

	return cfg, nil
}

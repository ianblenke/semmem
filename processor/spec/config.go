package spec

import (
	"encoding/json"
	"fmt"

	"github.com/c360/semstreams/errors"
)

// Config holds configuration for the Processor component
type Config struct {
	// Ports configuration
	Ports PortsConfig `json:"ports"`

	// ExtractSections enables section extraction from markdown
	ExtractSections bool `json:"extract_sections,omitempty"`

	// ParseFrontmatter enables YAML frontmatter parsing
	ParseFrontmatter bool `json:"parse_frontmatter,omitempty"`

	// DetectReferences enables cross-reference detection
	DetectReferences bool `json:"detect_references,omitempty"`

	// StoreContent stores full content in ObjectStore
	StoreContent bool `json:"store_content,omitempty"`
}

// PortsConfig defines the input/output port configuration
type PortsConfig struct {
	Inputs  []InputPort  `json:"inputs"`
	Outputs []OutputPort `json:"outputs"`
}

// InputPort defines a NATS input port configuration
type InputPort struct {
	Name    string `json:"name"`
	Subject string `json:"subject"`
}

// OutputPort defines a NATS output port configuration
type OutputPort struct {
	Name    string `json:"name"`
	Subject string `json:"subject"`
}

// DefaultConfig returns default configuration for Processor
func DefaultConfig() Config {
	return Config{
		Ports: PortsConfig{
			Inputs: []InputPort{
				{
					Name:    "specs_in",
					Subject: "semmem.raw.specs",
				},
			},
			Outputs: []OutputPort{
				{
					Name:    "entities_out",
					Subject: "semmem.entities.spec",
				},
			},
		},
		ExtractSections:  true,
		ParseFrontmatter: true,
		DetectReferences: true,
		StoreContent:     true,
	}
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if len(c.Ports.Inputs) == 0 {
		return errors.WrapInvalid(fmt.Errorf("no input ports"), "Config", "Validate", "at least one input port required")
	}

	if len(c.Ports.Outputs) == 0 {
		return errors.WrapInvalid(fmt.Errorf("no output ports"), "Config", "Validate", "at least one output port required")
	}

	for _, port := range c.Ports.Inputs {
		if port.Subject == "" {
			return errors.WrapInvalid(fmt.Errorf("missing subject for port %s", port.Name), "Config", "Validate", "input port subject required")
		}
	}

	for _, port := range c.Ports.Outputs {
		if port.Subject == "" {
			return errors.WrapInvalid(fmt.Errorf("missing subject for port %s", port.Name), "Config", "Validate", "output port subject required")
		}
	}

	return nil
}

// SafeUnmarshal unmarshals configuration with defaults
func SafeUnmarshal(data []byte) (Config, error) {
	cfg := DefaultConfig()

	if len(data) > 0 {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return cfg, errors.WrapInvalid(err, "Config", "ParseConfig", "unmarshal JSON config")
		}
	}

	if err := cfg.Validate(); err != nil {
		return cfg, errors.WrapInvalid(err, "Config", "ParseConfig", "validate config")
	}

	return cfg, nil
}

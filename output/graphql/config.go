package graphql

import (
	"encoding/json"
	"fmt"

	"github.com/c360/semstreams/errors"
)

// ServerConfig holds configuration for the GraphQL server
type ServerConfig struct {
	// HTTPPort is the port to serve on
	HTTPPort int `json:"http_port,omitempty"`

	// Path is the GraphQL endpoint path
	Path string `json:"path,omitempty"`

	// Playground enables the GraphQL playground UI
	Playground bool `json:"playground,omitempty"`

	// EnableSubscriptions enables GraphQL subscriptions
	EnableSubscriptions bool `json:"enable_subscriptions,omitempty"`

	// EnableIntrospection enables schema introspection
	EnableIntrospection bool `json:"enable_introspection,omitempty"`

	// MaxQueryDepth limits nested query depth
	MaxQueryDepth int `json:"max_query_depth,omitempty"`

	// MaxQueryComplexity limits query complexity
	MaxQueryComplexity int `json:"max_query_complexity,omitempty"`
}

// DefaultConfig returns default configuration for GraphQL server
func DefaultConfig() ServerConfig {
	return ServerConfig{
		HTTPPort:            8090,
		Path:                "/graphql",
		Playground:          true,
		EnableSubscriptions: true,
		EnableIntrospection: true,
		MaxQueryDepth:       10,
		MaxQueryComplexity:  1000,
	}
}

// Validate checks if the configuration is valid
func (c *ServerConfig) Validate() error {
	if c.HTTPPort <= 0 || c.HTTPPort > 65535 {
		return errors.WrapInvalid(
			fmt.Errorf("invalid port: %d", c.HTTPPort),
			"ServerConfig", "Validate", "http_port must be between 1 and 65535")
	}

	if c.Path == "" {
		return errors.WrapInvalid(
			fmt.Errorf("empty path"),
			"ServerConfig", "Validate", "path cannot be empty")
	}

	if c.MaxQueryDepth <= 0 {
		return errors.WrapInvalid(
			fmt.Errorf("invalid depth: %d", c.MaxQueryDepth),
			"ServerConfig", "Validate", "max_query_depth must be positive")
	}

	if c.MaxQueryComplexity <= 0 {
		return errors.WrapInvalid(
			fmt.Errorf("invalid complexity: %d", c.MaxQueryComplexity),
			"ServerConfig", "Validate", "max_query_complexity must be positive")
	}

	return nil
}

// SafeUnmarshal unmarshals configuration with defaults
func SafeUnmarshal(data []byte) (ServerConfig, error) {
	cfg := DefaultConfig()

	if len(data) > 0 {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return cfg, errors.WrapInvalid(err, "ServerConfig", "SafeUnmarshal", "unmarshal JSON config")
		}
	}

	if err := cfg.Validate(); err != nil {
		return cfg, errors.WrapInvalid(err, "ServerConfig", "SafeUnmarshal", "validate config")
	}

	return cfg, nil
}

package mcp

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/c360/semstreams/errors"
)

// Config holds configuration for the MCP server
type Config struct {
	// Transport specifies the MCP transport (stdio only for now)
	Transport string `json:"transport,omitempty"`

	// GraphQLURL is the URL of the GraphQL server
	GraphQLURL string `json:"graphql_url,omitempty"`

	// CacheTTL is how long to cache entity results
	CacheTTL time.Duration `json:"cache_ttl,omitempty"`

	// EnableSemanticSearch enables semantic search via IndexEngine
	EnableSemanticSearch bool `json:"enable_semantic_search,omitempty"`

	// EnableGraphQueries enables graph traversal queries
	EnableGraphQueries bool `json:"enable_graph_queries,omitempty"`

	// MaxSearchResults limits search result count
	MaxSearchResults int `json:"max_search_results,omitempty"`

	// MaxRelationshipDepth limits graph traversal depth
	MaxRelationshipDepth int `json:"max_relationship_depth,omitempty"`
}

// DefaultConfig returns default configuration for MCP server
func DefaultConfig() Config {
	return Config{
		Transport:            "stdio",
		GraphQLURL:           "http://localhost:8090/graphql",
		CacheTTL:             5 * time.Minute,
		EnableSemanticSearch: true,
		EnableGraphQueries:   true,
		MaxSearchResults:     50,
		MaxRelationshipDepth: 3,
	}
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.Transport != "stdio" {
		return fmt.Errorf("only stdio transport is supported")
	}

	if c.GraphQLURL == "" {
		return fmt.Errorf("graphql_url is required")
	}

	if c.CacheTTL < 0 {
		return fmt.Errorf("cache_ttl cannot be negative")
	}

	if c.MaxSearchResults <= 0 {
		return fmt.Errorf("max_search_results must be positive")
	}

	if c.MaxRelationshipDepth <= 0 {
		return fmt.Errorf("max_relationship_depth must be positive")
	}

	return nil
}

// SafeUnmarshal unmarshals configuration with defaults
func SafeUnmarshal(data []byte) (Config, error) {
	cfg := DefaultConfig()

	if len(data) > 0 {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return cfg, errors.WrapInvalid(err, "MCPConfig", "ParseConfig", "unmarshal JSON config")
		}
	}

	if err := cfg.Validate(); err != nil {
		return cfg, errors.WrapInvalid(err, "MCPConfig", "ParseConfig", "validate config")
	}

	return cfg, nil
}

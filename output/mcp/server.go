package mcp

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/c360/semstreams/component"
	"github.com/c360/semstreams/natsclient"

	"github.com/c360/semstreams/errors"
)

// Server provides Model Context Protocol server for AI agent integration
//
// NOTE: This is a scaffold implementation. Full MCP protocol implementation requires:
// - JSON-RPC 2.0 over stdio
// - Tool registration and discovery
// - Schema introspection
// - Proper error handling per MCP spec
//
// See: https://modelcontextprotocol.io/docs/spec
type Server struct {
	config        Config
	natsClient    *natsclient.Client
	graphqlClient *GraphQLClient
	logger        *slog.Logger
	state         component.State
	healthy       bool
	errorCount    int
	lastError     string
	startTime     time.Time
	mu            sync.RWMutex

	// Lifecycle management
	stopCh chan struct{}

	// MCP protocol components
	toolRegistry  *ToolRegistry
	stdioHandler  *StdioHandler
	stdioCtx      context.Context
	stdioCancel   context.CancelFunc
	stdioShutdown chan error

	// TODO: Add cache for entity lookups
}

// ComponentDependencies are the dependencies required by Server
type ComponentDependencies struct {
	NATSClient *natsclient.Client
	Logger     *slog.Logger
}

// NewServer creates a new MCP server component
func NewServer(cfg Config, deps ComponentDependencies) (*Server, error) {
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	if deps.NATSClient == nil {
		return nil, errors.WrapFatal(fmt.Errorf("nil NATS client"), "Server", "NewServer", "NATS client required")
	}

	logger := deps.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return &Server{
		config:     cfg,
		natsClient: deps.NATSClient,
		logger:     logger,
		state:      component.StateCreated,
		healthy:    true,
		stopCh:     make(chan struct{}),
	}, nil
}

// Initialize sets up the MCP server
func (s *Server) Initialize() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.state != component.StateCreated {
		return fmt.Errorf("component already initialized")
	}

	// Initialize GraphQL client
	s.graphqlClient = NewGraphQLClient(s.config.GraphQLURL)
	s.logger.Info("GraphQL client initialized", "url", s.config.GraphQLURL)

	// Initialize tool registry and register tools
	if err := s.RegisterTools(); err != nil {
		return errors.WrapFatal(err, "Server", "Initialize", "register tools")
	}

	// Initialize stdio handler
	s.stdioHandler = NewStdioHandler(s)
	s.stdioShutdown = make(chan error, 1)

	// TODO: Initialize cache

	s.state = component.StateInitialized
	s.logger.Info("Server initialized")

	return nil
}

// Start begins serving MCP requests
func (s *Server) Start(ctx context.Context) error {
	s.mu.Lock()
	if s.state != component.StateInitialized {
		s.mu.Unlock()
		return fmt.Errorf("component not initialized")
	}
	s.state = component.StateStarted
	s.startTime = time.Now()
	s.mu.Unlock()

	s.logger.Info("Server starting")

	// Create stdio context for cancellation
	s.stdioCtx, s.stdioCancel = context.WithCancel(ctx)

	// Start stdio handler in goroutine
	go func() {
		err := s.stdioHandler.Start(s.stdioCtx)
		s.stdioShutdown <- err
	}()

	// TODO: Start cache invalidation listener

	s.logger.Info("Server started, processing MCP requests on stdio")

	// Block until context cancellation, explicit stop, or stdio shutdown
	select {
	case <-ctx.Done():
		// Context cancelled - initiate graceful shutdown
		s.logger.Info("Server context cancelled, shutting down")
		return s.Stop(30 * time.Second)
	case <-s.stopCh:
		// Explicit stop requested via Stop() method
		return nil
	case err := <-s.stdioShutdown:
		// Stdio handler exited (likely EOF on stdin)
		s.logger.Info("Stdio handler exited", "error", err)
		return err
	}
}

// Stop stops the MCP server
func (s *Server) Stop(timeout time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.state != component.StateStarted {
		return nil // Already stopped
	}

	s.logger.Info("Server stopping")

	// Signal stop channel (non-blocking in case already closed)
	select {
	case <-s.stopCh:
		// Already closed
	default:
		close(s.stopCh)
	}

	// Stop stdio handler
	if s.stdioCancel != nil {
		s.stdioCancel()
	}
	if s.stdioHandler != nil {
		s.stdioHandler.Stop()
	}

	// Wait for stdio handler to complete with timeout
	select {
	case <-s.stdioShutdown:
		s.logger.Info("Stdio handler stopped gracefully")
	case <-time.After(timeout):
		s.logger.Warn("Stdio handler stop timed out")
	}

	// TODO: Cleanup cache

	s.state = component.StateStopped
	s.logger.Info("Server stopped")

	return nil
}

// Discoverable interface implementation

// Meta returns component metadata including name, type, description, and version.
func (s *Server) Meta() component.Metadata {
	return component.Metadata{
		Name:        "mcp",
		Type:        "output",
		Description: "Model Context Protocol server for AI agent integration (scaffold)",
		Version:     "0.1.0",
	}
}

// InputPorts returns the input ports that this component consumes from.
func (s *Server) InputPorts() []component.Port {
	return []component.Port{} // No input ports for output component
}

// OutputPorts returns the output ports that this component produces to.
func (s *Server) OutputPorts() []component.Port {
	return []component.Port{} // MCP uses stdio, not NATS
}

// ConfigSchema returns the JSON schema for component configuration.
func (s *Server) ConfigSchema() component.ConfigSchema {
	return component.ConfigSchema{
		Properties: map[string]component.PropertySchema{
			"transport": {
				Type:        "string",
				Description: "MCP transport protocol",
				Default:     "stdio",
			},
			"cache_ttl": {
				Type:        "string",
				Description: "Cache TTL for entity lookups",
				Default:     "5m",
			},
			"enable_semantic_search": {
				Type:        "bool",
				Description: "Enable semantic search",
				Default:     true,
			},
			"enable_graph_queries": {
				Type:        "bool",
				Description: "Enable graph traversal queries",
				Default:     true,
			},
			"max_search_results": {
				Type:        "int",
				Description: "Maximum search results",
				Default:     50,
			},
			"max_relationship_depth": {
				Type:        "int",
				Description: "Maximum graph traversal depth",
				Default:     3,
			},
		},
		Required: []string{},
	}
}

// Health returns the current health status of the component.
func (s *Server) Health() component.HealthStatus {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var uptime time.Duration
	if !s.startTime.IsZero() {
		uptime = time.Since(s.startTime)
	}

	return component.HealthStatus{
		Healthy:    s.healthy,
		LastCheck:  time.Now(),
		ErrorCount: s.errorCount,
		LastError:  s.lastError,
		Uptime:     uptime,
	}
}

// DataFlow returns metrics about message throughput and processing rates.
func (s *Server) DataFlow() component.FlowMetrics {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return component.FlowMetrics{
		MessagesPerSecond: 0, // Not applicable for stdio
		BytesPerSecond:    0,
		ErrorRate:         0,
		LastActivity:      time.Now(),
	}
}

// Tool handler methods (scaffold)
// TODO: Implement these methods with full MCP protocol

// handleGetEntity retrieves an entity by ID
// func (s *Server) handleGetEntity(params map[string]interface{}) (interface{}, error)

// handleSearch searches across entity types
// func (s *Server) handleSearch(params map[string]interface{}) (interface{}, error)

// handleFindRelated finds related entities
// func (s *Server) handleFindRelated(params map[string]interface{}) (interface{}, error)

// handleGetSpec gets a spec by name
// func (s *Server) handleGetSpec(params map[string]interface{}) (interface{}, error)

// handleSchema returns schema information
// func (s *Server) handleSchema(params map[string]interface{}) (interface{}, error)

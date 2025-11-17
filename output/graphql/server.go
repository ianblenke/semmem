package graphql

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/c360/semstreams/component"
	graphquery "github.com/c360/semstreams/graph/query"
	"github.com/c360/semstreams/natsclient"

	"github.com/c360/semstreams/errors"
)

// Server provides GraphQL query interface for SemMem semantic graph
//
// NOTE: This is a scaffold implementation. Full GraphQL server requires:
// - gqlgen code generation from schema
// - Resolver implementations for all queries
// - NATS integration for querying GraphProcessor
// - Subscription support for real-time updates
// - Dataloader pattern to avoid N+1 queries
//
// See: https://gqlgen.com/
type Server struct {
	config     ServerConfig
	natsClient *natsclient.Client
	logger     *slog.Logger
	state      component.State
	healthy    bool
	errorCount int
	lastError  string
	startTime  time.Time
	mu         sync.RWMutex

	// HTTP server and GraphQL handler
	httpServer *http.Server
	resolver   *Resolver

	// Lifecycle management
	stopCh chan struct{}

	// TODO: Add subscription manager
	// TODO: Add dataloader for batching
}

// ComponentDependencies are the dependencies required by Server
type ComponentDependencies struct {
	NATSClient *natsclient.Client
	Logger     *slog.Logger
}

// NewServer creates a new GraphQL server component
func NewServer(cfg ServerConfig, deps ComponentDependencies) (*Server, error) {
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

	// Create graph query client for path traversal queries
	graphQueryClient, err := graphquery.NewClient(context.Background(), deps.NATSClient, graphquery.DefaultConfig())
	if err != nil {
		return nil, errors.WrapTransient(err, "Server", "NewServer", "create graph query client")
	}

	// Create resolver with dependencies
	resolver := &Resolver{
		natsClient:       deps.NATSClient,
		graphQueryClient: graphQueryClient,
		logger:           logger,
	}

	return &Server{
		config:     cfg,
		natsClient: deps.NATSClient,
		logger:     logger,
		state:      component.StateCreated,
		healthy:    true,
		resolver:   resolver,
		stopCh:     make(chan struct{}),
	}, nil
}

// Initialize sets up the GraphQL server
func (s *Server) Initialize() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.state != component.StateCreated {
		return fmt.Errorf("component already initialized")
	}

	// Create GraphQL handler
	srv := handler.NewDefaultServer(NewExecutableSchema(Config{Resolvers: s.resolver}))

	// Setup HTTP mux
	mux := http.NewServeMux()

	// GraphQL endpoint
	mux.Handle(s.config.Path, srv)

	// Playground endpoint (if enabled)
	if s.config.Playground {
		mux.Handle("/", playground.Handler("GraphQL Playground", s.config.Path))
		s.logger.Info("GraphQL Playground enabled", "url", fmt.Sprintf("http://localhost:%d/", s.config.HTTPPort))
	}

	// Create HTTP server
	s.httpServer = &http.Server{
		Addr:    fmt.Sprintf(":%d", s.config.HTTPPort),
		Handler: mux,
	}

	s.state = component.StateInitialized
	s.logger.Info("Server initialized", "port", s.config.HTTPPort, "path", s.config.Path)

	return nil
}

// Start begins serving GraphQL requests
func (s *Server) Start(ctx context.Context) error {
	s.mu.Lock()
	if s.state != component.StateInitialized {
		s.mu.Unlock()
		return fmt.Errorf("component not initialized")
	}
	s.state = component.StateStarted
	s.startTime = time.Now()
	httpServer := s.httpServer
	s.mu.Unlock()

	s.logger.Info("Server starting", "port", s.config.HTTPPort, "path", s.config.Path)

	// Start HTTP server in goroutine
	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.mu.Lock()
			s.errorCount++
			s.lastError = err.Error()
			s.healthy = false
			s.mu.Unlock()
			s.logger.Error("HTTP server error", "error", err)
		}
	}()

	s.logger.Info("Server started", "port", s.config.HTTPPort, "endpoint", s.config.Path)

	// Block until context cancellation or explicit stop
	select {
	case <-ctx.Done():
		// Context cancelled - initiate graceful shutdown
		s.logger.Info("Server context cancelled, shutting down")
		// Use a reasonable default timeout for shutdown
		return s.Stop(30 * time.Second)
	case <-s.stopCh:
		// Explicit stop requested via Stop() method
		return nil
	}
}

// Stop stops the GraphQL server
func (s *Server) Stop(timeout time.Duration) error {
	s.mu.Lock()
	if s.state != component.StateStarted {
		s.mu.Unlock()
		return nil // Already stopped
	}
	httpServer := s.httpServer
	s.mu.Unlock()

	s.logger.Info("Server stopping")

	// Signal stop channel (non-blocking in case already closed)
	select {
	case <-s.stopCh:
		// Already closed
	default:
		close(s.stopCh)
	}

	// Create context with timeout for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// Shutdown HTTP server gracefully
	if err := httpServer.Shutdown(ctx); err != nil {
		s.logger.Error("Failed to shutdown HTTP server gracefully", "error", err)
		return fmt.Errorf("HTTP server shutdown error: %w", err)
	}

	s.mu.Lock()
	s.state = component.StateStopped
	s.mu.Unlock()

	s.logger.Info("Server stopped")

	return nil
}

// Discoverable interface implementation

// Meta returns component metadata including name, type, description, and version.
func (s *Server) Meta() component.Metadata {
	return component.Metadata{
		Name:        "graphql",
		Type:        "output",
		Description: "GraphQL server for token-efficient AI agent queries (scaffold)",
		Version:     "0.1.0",
	}
}

// InputPorts returns the input ports that this component consumes from.
func (s *Server) InputPorts() []component.Port {
	return []component.Port{} // No input ports for output component
}

// OutputPorts returns the output ports that this component produces to.
func (s *Server) OutputPorts() []component.Port {
	return []component.Port{} // GraphQL uses HTTP, not NATS
}

// ConfigSchema returns the JSON schema for component configuration.
func (s *Server) ConfigSchema() component.ConfigSchema {
	return component.ConfigSchema{
		Properties: map[string]component.PropertySchema{
			"http_port": {
				Type:        "int",
				Description: "HTTP port to serve on",
				Default:     8080,
			},
			"path": {
				Type:        "string",
				Description: "GraphQL endpoint path",
				Default:     "/graphql",
			},
			"playground": {
				Type:        "bool",
				Description: "Enable GraphQL Playground UI",
				Default:     true,
			},
			"enable_subscriptions": {
				Type:        "bool",
				Description: "Enable GraphQL subscriptions",
				Default:     true,
			},
			"max_query_depth": {
				Type:        "int",
				Description: "Maximum query nesting depth",
				Default:     10,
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
		MessagesPerSecond: 0, // TODO: Track query rate
		BytesPerSecond:    0,
		ErrorRate:         0,
		LastActivity:      time.Now(),
	}
}

// Resolver methods (scaffold)
// TODO: Implement these with gqlgen

// QueryResolver handles Query type
// type QueryResolver struct {
//     server *Server
// }

// SpecResolver handles Spec type
// type SpecResolver struct {
//     server *Server
// }

// DocResolver handles Doc type
// type DocResolver struct {
//     server *Server
// }

// SubscriptionResolver handles Subscription type
// type SubscriptionResolver struct {
//     server *Server
// }

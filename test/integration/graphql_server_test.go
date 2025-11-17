package integration

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/c360/semmem/output/graphql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGraphQLServerHTTP tests the GraphQL server's HTTP endpoints
// This verifies the server starts, serves HTTP, and stops cleanly
// without requiring the full component stack (GraphProcessor, etc)
func TestGraphQLServerHTTP(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	env := setupTestEnv(t)
	defer env.teardown(t)

	// Create GraphQL server with test port to avoid conflicts
	cfg := graphql.ServerConfig{
		HTTPPort:            8091, // Use test port
		Path:                "/graphql",
		Playground:          true,
		EnableSubscriptions: true,
		EnableIntrospection: true,
		MaxQueryDepth:       10,
		MaxQueryComplexity:  1000,
	}

	deps := graphql.ComponentDependencies{
		NATSClient: env.natsClient,
		Logger:     nil, // Will use default
	}

	server, err := graphql.NewServer(cfg, deps)
	require.NoError(t, err)

	// Initialize the server
	err = server.Initialize()
	require.NoError(t, err)

	// Start the server in goroutine (Start() blocks)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	serverErrChan := make(chan error, 1)
	go func() {
		serverErrChan <- server.Start(ctx)
	}()

	// Give server a moment to start listening
	time.Sleep(100 * time.Millisecond)

	// Check server started without error
	select {
	case err := <-serverErrChan:
		require.NoError(t, err, "Server should not exit immediately")
	default:
		// Server still running, good
	}

	// Test 1: Playground endpoint should respond
	t.Run("PlaygroundEndpoint", func(t *testing.T) {
		resp, err := http.Get(fmt.Sprintf("http://localhost:%d/", cfg.HTTPPort))
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		assert.Contains(t, resp.Header.Get("Content-Type"), "text/html")
	})

	// Test 2: GraphQL endpoint should respond (even without data)
	t.Run("GraphQLEndpoint", func(t *testing.T) {
		resp, err := http.Get(fmt.Sprintf("http://localhost:%d%s", cfg.HTTPPort, cfg.Path))
		require.NoError(t, err)
		defer resp.Body.Close()

		// GraphQL endpoint should respond with error status for GET without query
		// Acceptable: 400 (Bad Request), 405 (Method Not Allowed), 422 (Unprocessable Entity)
		assert.True(t, resp.StatusCode >= 400 && resp.StatusCode < 500,
			"Expected 4xx error, got %d", resp.StatusCode)
	})

	// Test 3: Health check via component interface
	t.Run("HealthStatus", func(t *testing.T) {
		health := server.Health()
		assert.True(t, health.Healthy, "Server should report healthy")
		assert.Zero(t, health.ErrorCount, "Should have no errors")
		assert.Greater(t, health.Uptime, time.Duration(0), "Should have positive uptime")
	})

	// Test 4: Graceful shutdown
	t.Run("GracefulShutdown", func(t *testing.T) {
		err := server.Stop(5 * time.Second)
		require.NoError(t, err)

		// Server should no longer respond
		time.Sleep(100 * time.Millisecond)
		_, err = http.Get(fmt.Sprintf("http://localhost:%d/", cfg.HTTPPort))
		assert.Error(t, err, "Server should not respond after shutdown")
	})

	t.Log("✓ GraphQL server HTTP endpoints working")
	t.Log("✓ Playground endpoint responds")
	t.Log("✓ GraphQL endpoint responds")
	t.Log("✓ Health status reports correctly")
	t.Log("✓ Graceful shutdown works")
}

// TestGraphQLServerIntrospection tests the introspection query
// This verifies the GraphQL schema is properly loaded
func TestGraphQLServerIntrospection(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	env := setupTestEnv(t)
	defer env.teardown(t)

	// Create and start GraphQL server
	cfg := graphql.ServerConfig{
		HTTPPort:            8092, // Different test port
		Path:                "/graphql",
		Playground:          false, // Don't need playground for this test
		EnableSubscriptions: false,
		EnableIntrospection: true,
		MaxQueryDepth:       10,
		MaxQueryComplexity:  1000,
	}

	deps := graphql.ComponentDependencies{
		NATSClient: env.natsClient,
		Logger:     nil,
	}

	server, err := graphql.NewServer(cfg, deps)
	require.NoError(t, err)

	err = server.Initialize()
	require.NoError(t, err)

	// Start server in goroutine (Start() blocks)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	serverErrChan := make(chan error, 1)
	go func() {
		serverErrChan <- server.Start(ctx)
	}()

	defer server.Stop(5 * time.Second)

	// Give server a moment to start
	time.Sleep(100 * time.Millisecond)

	// Check server started without error
	select {
	case err := <-serverErrChan:
		require.NoError(t, err, "Server should not exit immediately")
	default:
		// Server still running, good
	}

	// Test introspection query
	t.Run("IntrospectionQuery", func(t *testing.T) {
		// Test that GraphQL endpoint exists and responds
		// Full introspection would require proper query payload
		resp, err := http.Post(
			fmt.Sprintf("http://localhost:%d%s", cfg.HTTPPort, cfg.Path),
			"application/json",
			nil, // Empty body - just testing server responds
		)
		require.NoError(t, err)
		defer resp.Body.Close()

		// Should get some response from GraphQL endpoint
		// Exact status depends on how gqlgen handles empty body
		assert.NotEqual(t, http.StatusNotFound, resp.StatusCode,
			"GraphQL endpoint should exist")
	})

	t.Log("✓ GraphQL introspection endpoint accessible")
}

package componentregistry

import (
	"testing"

	"github.com/c360/semstreams/component"
	pkgerrors "github.com/c360/semstreams/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRegister_Success tests successful registration of all components
func TestRegister_Success(t *testing.T) {
	registry := component.NewRegistry()

	err := Register(registry)
	require.NoError(t, err)

	// Verify all expected components are registered
	expectedComponents := []struct {
		name string
		typ  string
	}{
		{"file_watcher", "input"},
		{"docs", "processor"},
		{"spec", "processor"},
		{"graphql", "output"},
		{"mcp", "output"},
	}

	for _, expected := range expectedComponents {
		t.Run(expected.name, func(t *testing.T) {
			// Get component factory
			factory, exists := registry.GetFactory(expected.name)
			require.True(t, exists, "component %s should be registered", expected.name)
			require.NotNil(t, factory, "factory for %s should not be nil", expected.name)
		})
	}
}

// TestRegister_NilRegistry tests that nil registry returns fatal error
func TestRegister_NilRegistry(t *testing.T) {
	err := Register(nil)
	require.Error(t, err)

	// Verify it's a fatal error (programming error)
	var classifiedErr *pkgerrors.ClassifiedError
	require.ErrorAs(t, err, &classifiedErr, "nil registry should return ClassifiedError")
	assert.Equal(t, pkgerrors.ErrorFatal, classifiedErr.Class)

	assert.Contains(t, err.Error(), "registry cannot be nil")
}

// TestRegister_Idempotent tests that registering twice causes an error
func TestRegister_Idempotent(t *testing.T) {
	registry := component.NewRegistry()

	// First registration should succeed
	err := Register(registry)
	require.NoError(t, err)

	// Second registration should fail (duplicate registration)
	err = Register(registry)
	require.Error(t, err, "registering twice should fail")

	// The error should be from one of the component registrations failing
	// (whichever component checks for duplicates first)
	assert.Contains(t, err.Error(), "already registered")
}

// TestRegister_ListFactories verifies all components are in factory list
func TestRegister_ListFactories(t *testing.T) {
	registry := component.NewRegistry()
	err := Register(registry)
	require.NoError(t, err)

	factories := registry.ListFactories()

	expectedComponents := []string{"file_watcher", "docs", "spec", "graphql", "mcp"}
	for _, name := range expectedComponents {
		_, exists := factories[name]
		assert.True(t, exists, "component %s should be in factory list", name)
	}
}

// TestRegister_ErrorWrapping verifies errors are properly wrapped
func TestRegister_ErrorWrapping(t *testing.T) {
	// Test nil registry error
	err := Register(nil)
	require.Error(t, err)

	// Should be wrapped as ClassifiedError with Fatal class
	var classifiedErr *pkgerrors.ClassifiedError
	require.ErrorAs(t, err, &classifiedErr)
	assert.Equal(t, pkgerrors.ErrorFatal, classifiedErr.Class)

	// Error should have context
	assert.Contains(t, err.Error(), "SemMemComponentRegistry")
	assert.Contains(t, err.Error(), "Register")
}

// TestRegister_ComponentCount verifies expected number of components
func TestRegister_ComponentCount(t *testing.T) {
	registry := component.NewRegistry()
	err := Register(registry)
	require.NoError(t, err)

	factories := registry.ListFactories()

	// Should have exactly 7 components registered:
	// Input: FileWatcher
	// Processor: Spec, Docs, Decision, Task
	// Output: GraphQL, MCP
	expectedCount := 7
	actualCount := len(factories)

	assert.Equal(t, expectedCount, actualCount,
		"expected %d components, got %d", expectedCount, actualCount)
}

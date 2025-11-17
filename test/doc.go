// Package test provides testing utilities and fixtures for SemMem components.
//
// # Testing Layers
//
// SemMem follows SemStreams testing patterns with three layers:
//
// 1. **Unit Tests**: Pure logic testing without external dependencies
//   - Entity parsing and extraction
//   - Vocabulary validation
//   - Relationship detection
//
// 2. **Integration Tests**: Real NATS infrastructure via testcontainers
//   - Component message flows
//   - GraphProcessor interactions
//   - End-to-end data pipelines
//
// 3. **E2E Tests**: Full workflow validation
//   - File → Entity → Graph → Query
//   - GitHub → Entities → MCP
//   - Multi-source search
//
// # NATS Test Infrastructure
//
// Integration tests use real NATS via testcontainers (NOT mocks):
//
//	func TestComponentIntegration(t *testing.T) {
//	    // Skip in short mode
//	    if testing.Short() {
//	        t.Skip("Skipping integration test in short mode")
//	    }
//
//	    // Get shared NATS client with JetStream
//	    tc := test.GetSharedNATSClient(t)
//
//	    // Use real NATS for testing
//	    // ...
//	}
//
// # Fixtures
//
// Test fixtures are provided in `test/fixtures/`:
//   - `specs/` - Sample specification markdown files
//   - `docs/` - Sample documentation files
//   - `github/` - Sample GitHub API responses (Issues, Discussions, PRs)
//   - `entities/` - Sample entity JSON for validation
//
// # Custom Assertions
//
// Entity-specific assertions are provided in `test/assertions.go`:
//
//	test.AssertEntityID(t, entity.ID, "org.semmem.semstreams.spec.001")
//	test.AssertHasRelationship(t, entity, "spec.references", "org.semmem.semstreams.spec.002")
//	test.AssertHasAttribute(t, entity, "title", "SemMem Specification")
//
// # Best Practices
//
// 1. **Use Real Dependencies**: Use testcontainers NATS, not mocks
// 2. **Explicit Synchronization**: Use channels/waitgroups, not sleeps
// 3. **Test Behavior**: Test outcomes, not implementation details
// 4. **CI-Ready**: All tests pass in CI with `go test ./...`
// 5. **Short Mode**: Skip integration tests with `-short` flag
//
// # Running Tests
//
//	# All tests (including integration)
//	go test ./...
//
//	# Unit tests only (skip integration)
//	go test -short ./...
//
//	# Verbose output
//	go test -v ./...
//
//	# Race detector
//	go test -race ./...
//
//	# Coverage
//	go test -coverprofile=coverage.out ./...
//	go tool cover -html=coverage.out
package test

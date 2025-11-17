# SemMem Integration Tests

This package contains end-to-end integration tests for SemMem Phase 1 functionality.

## Overview

These tests verify the complete workflow from file changes through entity creation to queries:

1. **File → Entity → Graph**: File watcher detects changes, processors parse and create entities, GraphProcessor stores them
2. **Relationships**: Cross-references between specs and docs create graph edges
3. **Queries**: Entities can be queried via NATS request-reply and GraphQL
4. **Real-time**: Entity updates trigger subscription events

## Test Scenarios

### TestSpecFileToEntityGraph
Tests the complete spec file workflow:
- Create spec file with YAML frontmatter
- FileWatcher detects change
- SpecProcessor parses and extracts entity
- Entity event published to NATS
- GraphProcessor stores entity
- Verify entity exists with correct properties

### TestSpecCrossReferences
Tests spec dependency relationships:
- Create spec B (dependency)
- Create spec A that depends on B
- Verify relationship edge created
- Query related specs
- Verify bidirectional relationship

### TestDocFileToEntityGraph
Tests doc file processing:
- Create doc file with spec references
- DocsProcessor parses and creates entity
- Detect cross-references in content
- Create edges to referenced specs
- Verify entity and edges exist

## Running Tests

### Quick Test (skips integration tests)
```bash
go test -short ./test/integration/...
```

### Full Integration Tests (requires Docker)
```bash
go test ./test/integration/... -v
```

The tests will automatically:
- Start NATS container via testcontainers
- Create temp directories for test fixtures
- Clean up all resources after tests

### Run Specific Test
```bash
go test ./test/integration/... -run TestSpecFileToEntityGraph -v
```

## Test Infrastructure

### Testcontainers
- NATS server started automatically
- JetStream enabled
- Clean isolation per test
- Automatic cleanup

### Temp Directories
- Each test gets temp directories for specs/ and docs/
- Files written during test are auto-cleaned up
- No filesystem pollution

### NATS Subscriptions
- Tests subscribe to relevant subjects
- Message channels with timeouts
- Helper functions for waiting on messages

## Test Fixtures

Sample test files in `test/fixtures/`:
- `specs/auth.md` - Authentication specification
- `specs/storage.md` - Storage specification
- `docs/architecture/overview.md` - Architecture doc

## Current Limitations

**Phase 1 Tests (Current)**:
- Tests simulate component behavior (SpecProcessor, DocsProcessor)
- Don't start full components (FileWatcher, GraphProcessor)
- Verify message structure and flow
- Establish testing patterns for Phase 2

**Phase 2 Tests (Future)**:
- Start full component stack
- Real FileWatcher monitoring files
- Real GraphProcessor storing entities
- Real GraphQL queries
- End-to-end system verification

## Adding New Tests

1. **Create Test File**: `test/integration/feature_test.go`
2. **Use Test Environment**: Call `setupTestEnv(t)` and defer `teardown(t)`
3. **Skip in Short Mode**: Add `if testing.Short() { t.Skip(...) }`
4. **Write Fixtures**: Create sample files in `test/fixtures/`
5. **Subscribe to Events**: Use `env.subscribeToSubject()`
6. **Verify Behavior**: Assert message structure and flow

## Example Test Structure

```go
func TestFeature(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping integration test in short mode")
    }

    env := setupTestEnv(t)
    defer env.teardown(t)

    // Subscribe to events
    msgChan := env.subscribeToSubject(t, "semmem.entities.>")

    // Create test fixture
    env.writeSpecFile(t, "test.md", content)

    // Simulate component behavior
    // ...publish messages...

    // Wait for and verify results
    msg := waitForMessage(t, msgChan, 5*time.Second)
    require.NotNil(t, msg)

    // Verify message structure
    // ...assertions...
}
```

## Dependencies

- `github.com/testcontainers/testcontainers-go` - Container management
- `github.com/stretchr/testify` - Assertions and test helpers
- `github.com/nats-io/nats.go` - NATS client
- `github.com/c360/semstreams/natsclient` - SemStreams NATS wrapper

## Debugging

Enable verbose output:
```bash
go test ./test/integration/... -v -run TestSpecFileToEntityGraph
```

Check NATS container logs:
```bash
docker logs <container-id>
```

Add logging in tests:
```go
t.Logf("Debug info: %v", data)
```

## CI Integration

Tests run in GitHub Actions:
```yaml
- name: Run Integration Tests
  run: go test ./test/integration/... -v
```

Docker is available in CI, so full integration tests run automatically.

## Next Steps

**Phase 1 Completion**:
- ✅ Test infrastructure and fixtures
- ✅ Basic entity flow tests
- ⏳ Real-time update tests
- ⏳ Search integration tests
- ⏳ MCP server tests

**Phase 2 Enhancement**:
- Start full component stack in tests
- GraphQL query testing
- Performance benchmarks
- Failure scenario testing
- Resource limit testing

---

*See `/docs/testing/INTEGRATION_TESTING.md` for framework-wide testing patterns.*

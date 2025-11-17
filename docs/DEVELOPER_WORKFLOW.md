# SemMem Developer Workflow

**Audience**: New developers contributing to SemMem
**Prerequisites**: Go 1.22+, Docker Desktop
**Last Updated**: 2025-11-12

## Quick Start

```bash
# 1. Clone the repository
git clone https://github.com/c360/semstreams
cd semstreams

# 2. Initialize Go workspace
go work init
go work use ./semstreams ./semembed ./semmem

# 3. Start integration infrastructure
cd semstreams
task integration:start  # Starts NATS + semembed

# 4. Run semmem tests
cd ../semmem
go test ./...

# 5. Start developing!
```

## Initial Setup

### 1. Go Workspace

SemStreams uses Go workspaces to manage multiple modules:

```
semstreams/          (root)
├── semstreams/      (core framework)
├── semembed/        (embedding service)
└── semmem/          (semantic memory - this project)
```

Initialize the workspace:
```bash
go work init
go work use ./semstreams ./semembed ./semmem
```

This allows local development across modules without publish/version cycles.

### 2. Integration Infrastructure

SemMem requires NATS JetStream and semembed for testing:

```bash
cd semstreams
task integration:start
```

This starts via Docker Compose:
- **NATS JetStream**: Message bus (localhost:4222)
- **semembed**: Embedding service (localhost:8080)

Verify it's running:
```bash
task semembed:health  # Should return 200 OK
```

Stop when done:
```bash
task integration:stop
task integration:clean  # Remove volumes
```

### 3. Development Tools

Install recommended tools:

```bash
# Linters
go install github.com/mgechev/revive@latest
go install honnef.co/go/tools/cmd/staticcheck@latest

# Test coverage
go install golang.org/x/tools/cmd/cover@latest

# bd for issue tracking (current)
go install github.com/steveyegge/beads/cmd/bd@latest
```

### 4. IDE Setup

**VS Code**: Install extensions
- Go (official)
- Go Test Explorer
- GraphQL

**GoLand**: Configure
- Enable Go modules
- Set go.work as workspace file
- Enable testcontainers support

## Development Cycle

### 1. Pick a Task

**Current**: Use bd (Phase 0-4)
```bash
bd ready              # Show unblocked tasks
bd show semstreams-xyz  # View task details
bd update semstreams-xyz --status in_progress
```

**Future**: Use SemMem (Phase 5+)
```graphql
query {
  tasks(status: "open", blocked: false) {
    id title blocked_by
  }
}
```

### 2. Create a Branch

```bash
git checkout -b feature/semstreams-xyz-description
```

Convention: `<type>/semstreams-<id>-<short-description>`
- `feature/` - New functionality
- `fix/` - Bug fix
- `refactor/` - Code restructuring
- `docs/` - Documentation only
- `test/` - Test improvements

### 3. Write Tests First (TDD)

SemMem follows test-driven development:

```go
// Step 1: Write failing test
func TestIssueProcessor_ExtractsReferences(t *testing.T) {
    // Arrange: Create test data
    issue := &entity.IssueEntity{
        Body: "Implements spec: auth.md, fixes #42",
    }

    // Act: Run processor
    relationships := processor.ExtractReferences(issue)

    // Assert: Verify expectations
    require.Len(t, relationships, 2)
    assert.Equal(t, "implements", relationships[0].Predicate)
}

// Step 2: Run test (it fails)
// go test ./processor/issue -v -run TestIssueProcessor_ExtractsReferences

// Step 3: Implement feature

// Step 4: Run test (it passes)
```

### 4. Run Tests

**Unit tests** (fast, no external dependencies):
```bash
go test ./pkg/yourpackage -v
```

**Integration tests** (requires NATS, uses testcontainers):
```bash
INTEGRATION_TESTS=1 go test ./pkg/yourpackage -v
```

**Full test suite**:
```bash
go test ./... -v
```

**With race detector**:
```bash
go test ./... -race
```

**Specific test**:
```bash
go test ./processor/issue -v -run TestIssueProcessor_ExtractsReferences
```

### 5. Run Linters

```bash
# Using taskfile (recommended)
task lint

# Or manually
revive -config revive.toml ./...
staticcheck ./...
go vet ./...
```

Fix any issues before committing.

### 6. Commit Changes

Follow conventional commits:

```bash
git add .
git commit -m "feat(issue): extract spec references from issue body

- Add regex pattern for 'Implements spec: X' detection
- Create implements relationship
- Add integration test for spec references

Closes semstreams-xyz"
```

Commit format: `<type>(<scope>): <subject>`

**Types**:
- `feat`: New feature
- `fix`: Bug fix
- `refactor`: Code restructure (no behavior change)
- `test`: Test improvements
- `docs`: Documentation only
- `chore`: Build/tooling changes

**Scope**: Component or package name (e.g., `issue`, `graphql`, `mcp`)

### 7. Push and Create PR

```bash
git push origin feature/semstreams-xyz-description
```

Create PR via GitHub CLI or web:
```bash
gh pr create \
  --title "Extract spec references in IssueProcessor" \
  --body "Implements spec reference detection for issue processor.

## Changes
- Add regex pattern for spec detection
- Create implements relationships
- Add integration test

## Testing
- Unit tests: `go test ./processor/issue`
- Integration tests pass

Closes semstreams-xyz"
```

### 8. Code Review

Wait for review. Address feedback:

```bash
# Make changes based on feedback
git add .
git commit -m "refactor(issue): use compiled regex for performance"
git push
```

### 9. Merge

Once approved, squash and merge via GitHub.

## Testing Strategy

### Three Levels of Testing

**1. Unit Tests** (`*_test.go`)
- Test individual functions
- No external dependencies
- Fast (milliseconds)
- Mock only external systems (not internal components)

```go
func TestExtractIssueReferences(t *testing.T) {
    // Pure function test
}
```

**2. Integration Tests** (`*_integration_test.go`)
- Test component interaction
- Use real NATS (testcontainers)
- Use real semembed (Docker)
- Slower (seconds)
- Skip with `testing.Short()`

```go
func TestIssueProcessor_Integration(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping integration test")
    }

    // Uses testcontainers for NATS
    natsClient := test.GetSharedNATSClient(t)
    // ...
}
```

**3. E2E Tests** (`test/integration/*_test.go`)
- Test complete workflows
- Multiple components together
- Realistic scenarios
- Slowest (seconds to minutes)

```go
func TestGitHubWorkflow_IssueToEntity(t *testing.T) {
    // FileWatcher → IssueSync → IssueProcessor → GraphProcessor
}
```

### Running Tests

```bash
# Fast (unit only)
go test ./... -short

# Full suite
go test ./...

# Integration only
INTEGRATION_TESTS=1 go test ./...

# With coverage
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Testing Philosophy

**We use real dependencies, not mocks**:
- ✅ Real NATS (testcontainers)
- ✅ Real semembed (Docker)
- ✅ Real fixtures (GitHub API responses)
- ❌ No mock interfaces
- ❌ No dependency injection for testing

**Why?** Tests that use real dependencies:
- Catch integration bugs
- Validate actual behavior
- Don't break when implementation changes
- Test what ships to production

See [BEST_PRACTICES.md](./BEST_PRACTICES.md) for testing patterns.

## Working with bd (Current)

**bd (beads)** is our temporary issue tracker during SemMem development.

### Common Commands

```bash
# List unblocked work
bd ready

# Show all open issues
bd list --status open

# View issue details
bd show semstreams-xyz

# Update issue status
bd update semstreams-xyz --status in_progress

# Close issue
bd close semstreams-xyz --reason "Completed in PR #42"

# Add dependency
bd dep semstreams-abc --depends-on semstreams-xyz

# Create new issue
bd create --type task --priority 2 \
  --title "Extract PR relationships" \
  --description "Parse PR body for spec/issue references"
```

### bd → GitHub Sync

**Manual sync** (for now):
1. Create GitHub issue for visibility
2. Link in bd issue: `bd update --external-ref "GH-123"`
3. Close both when work is done

**Future**: SemMem Phase 5 will automate this.

## Debugging

### View NATS Messages

```bash
# Subscribe to all semmem subjects
nats sub "semmem.>"

# Watch entity events
nats sub "semmem.entities.>"

# Watch graph mutations
nats sub "semmem.graph.>"
```

### Check semembed

```bash
# Health check
curl http://localhost:8080/health

# Embed test query
curl -X POST http://localhost:8080/embed \
  -H "Content-Type: application/json" \
  -d '{"texts":["test query"]}'
```

### View Logs

```bash
# semembed logs
task semembed:logs

# NATS logs
docker logs semstreams-nats-1
```

### Integration Test Debugging

Integration tests use testcontainers and can be slow. To debug:

```bash
# Run specific test with verbose output
go test ./test/integration -v -run TestIssueSync

# Keep containers alive after test failure
TESTCONTAINERS_RYUK_DISABLED=true go test ./test/integration -v
```

## Common Workflows

### Adding a New Processor

1. Create package: `processor/myprocessor/`
2. Implement processor interface (see `processor/issue/processor.go`)
3. Add doc.go
4. Write unit tests
5. Write integration test
6. Register in `componentregistry/register.go`
7. Update configs with example

### Adding GraphQL Query

1. Update schema: `output/graphql/schema.graphqls`
2. Regenerate code: `cd output/graphql && go run github.com/99designs/gqlgen generate`
3. Implement resolver: `output/graphql/resolvers.go`
4. Write test
5. Update docs

### Adding MCP Tool

1. Define tool in `output/mcp/registry.go`
2. Implement handler: `output/mcp/handlers.go`
3. Write test
4. Update docs

## Troubleshooting

### "NATS connection refused"

```bash
# Check NATS is running
docker ps | grep nats

# Restart integration stack
cd semstreams
task integration:stop
task integration:start
```

### "Testcontainers timeout"

```bash
# Check Docker is running
docker info

# Clean up containers
docker system prune -a
```

### "Cannot resolve local module"

```bash
# Reinitialize workspace
go work init
go work use ./semstreams ./semembed ./semmem
go work sync
```

### "Race condition detected"

Run with race detector for details:
```bash
go test ./... -race -v
```

Fix by using proper synchronization (mutexes, channels).

## Best Practices

- ✅ Write tests first (TDD)
- ✅ Use testcontainers for integration tests
- ✅ Follow error classification (WrapFatal/WrapTransient/WrapInvalid)
- ✅ Use structured logging (slog)
- ✅ Keep functions small and focused
- ✅ Document exported types and functions
- ❌ Don't mock internal components
- ❌ Don't skip integration tests
- ❌ Don't commit without running tests

See [BEST_PRACTICES.md](./BEST_PRACTICES.md) for detailed patterns.

## Getting Help

- **Documentation**: Start with [STRATEGIC_VISION.md](./STRATEGIC_VISION.md)
- **Issues**: Check `bd list` for current work
- **Patterns**: See [BEST_PRACTICES.md](./BEST_PRACTICES.md)
- **Design**: See [DESIGN_DECISIONS.md](./DESIGN_DECISIONS.md)
- **Questions**: Ask in project Slack/Discord

## Related Documentation

- [STRATEGIC_VISION.md](./STRATEGIC_VISION.md) - Why SemMem exists
- [BEST_PRACTICES.md](./BEST_PRACTICES.md) - Design patterns and conventions
- [CONTRIBUTING.md](./CONTRIBUTING.md) - PR guidelines and review checklist
- [DESIGN_DECISIONS.md](./DESIGN_DECISIONS.md) - Architecture rationale
- [SPEC_KIT_INTEGRATION.md](./SPEC_KIT_INTEGRATION.md) - Spec-kit workflow

## Summary

**Development cycle**:
1. Pick task (bd ready)
2. Create branch
3. Write tests first (TDD)
4. Implement feature
5. Run tests (unit + integration)
6. Run linters
7. Commit (conventional commits)
8. Create PR
9. Code review
10. Merge

**Key tools**:
- bd (temporary issue tracking)
- testcontainers (integration tests)
- NATS + semembed (infrastructure)

**Testing philosophy**:
- Use real dependencies
- No mocks for internal components
- Test what ships to production

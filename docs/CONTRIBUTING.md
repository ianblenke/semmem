# Contributing to SemMem

**Welcome!** SemMem is built with contributions from developers like you.

## Quick Links

- [Development Setup](./DEVELOPER_WORKFLOW.md#initial-setup)
- [Best Practices](./BEST_PRACTICES.md)
- [Strategic Vision](./STRATEGIC_VISION.md)
- [Design Decisions](./DESIGN_DECISIONS.md)

## Getting Started

### Prerequisites

- Go 1.22 or later
- Docker Desktop
- Git

### Setup

```bash
# Clone and setup workspace
git clone https://github.com/c360/semstreams
cd semstreams
go work init
go work use ./semstreams ./semembed ./semmem

# Start integration infrastructure
cd semstreams
task integration:start

# Run tests
cd ../semmem
go test ./...
```

See [DEVELOPER_WORKFLOW.md](./DEVELOPER_WORKFLOW.md) for detailed setup.

## How to Contribute

### 1. Find or Create an Issue

**Existing work**:
```bash
bd ready  # Show unblocked tasks
bd list --status open  # All open issues
```

**New work**: Create a bd issue first
```bash
bd create --type task --priority 2 \
  --title "Add semantic search to GraphQL" \
  --description "Implement similarity search in GraphQL resolver..."
```

### 2. Create a Branch

```bash
git checkout -b feature/semstreams-abc-short-description
```

Branch naming: `<type>/semstreams-<issue-id>-<description>`

Types:
- `feature/` - New functionality
- `fix/` - Bug fix
- `refactor/` - Code restructure
- `docs/` - Documentation
- `test/` - Test improvements

### 3. Write Tests First (TDD)

```go
// 1. Write failing test
func TestFeature(t *testing.T) {
    result := NewFeature()
    assert.Equal(t, expected, result)
}

// 2. Run test (fails)
// go test ./pkg/feature -v

// 3. Implement feature

// 4. Run test (passes)
```

### 4. Follow Code Standards

See [BEST_PRACTICES.md](./BEST_PRACTICES.md) for:
- Component design patterns
- Error handling (WrapFatal/WrapTransient/WrapInvalid)
- Testing with real dependencies
- NATS message patterns
- Goroutine management

### 5. Write Documentation

**Required**:
- Package doc.go for new packages
- Godoc comments for exported types/functions
- Update relevant markdown docs if behavior changes

**Example**:
```go
// Processor processes architectural decision records and creates
// entities in the semantic graph. It detects references to specs,
// issues, and other decisions.
//
// The processor follows the entity-processor-graph pattern and
// communicates via NATS JetStream.
type Processor struct {
    // ...
}
```

### 6. Run Quality Checks

```bash
# Run tests
go test ./...

# Run integration tests
INTEGRATION_TESTS=1 go test ./...

# Run with race detector
go test ./... -race

# Run linters
task lint

# Or manually
revive -config revive.toml ./...
staticcheck ./...
go vet ./...
```

All checks must pass before submitting PR.

### 7. Commit Changes

Use conventional commits:

```bash
git commit -m "feat(issue): extract spec references from issue body

- Add regex pattern for 'Implements spec: X' detection
- Create implements relationship
- Add integration test

Closes semstreams-abc"
```

**Commit Format**: `<type>(<scope>): <subject>`

**Types**:
- `feat` - New feature
- `fix` - Bug fix
- `refactor` - Code restructure (no behavior change)
- `test` - Test improvements
- `docs` - Documentation only
- `chore` - Build/tooling changes
- `perf` - Performance improvement

**Scope**: Component or package (e.g., `issue`, `graphql`, `mcp`)

**Subject**: Imperative mood ("add feature" not "added feature")

### 8. Push and Create PR

```bash
git push origin feature/semstreams-abc-description
```

Create PR via GitHub:

```bash
gh pr create \
  --title "Extract spec references in IssueProcessor" \
  --body "## Summary
Implements spec reference detection for issue processor.

## Changes
- Add regex pattern for 'Implements spec: X'
- Create implements relationship
- Add integration test with testcontainers

## Testing
- Unit tests: \`go test ./processor/issue\`
- Integration tests: \`INTEGRATION_TESTS=1 go test ./processor/issue\`
- All tests pass
- Linters pass

## Related Issues
Closes semstreams-abc"
```

## PR Guidelines

### PR Description

Include:
1. **Summary**: What does this PR do? (1-2 sentences)
2. **Changes**: Bullet list of specific changes
3. **Testing**: How was this tested?
4. **Related Issues**: Link to bd issue

### PR Size

- **Ideal**: < 400 lines changed
- **Maximum**: < 1000 lines
- **Large PRs**: Break into smaller PRs when possible

If you must submit a large PR, explain why in the description.

### Draft PRs

Use draft PRs for:
- Work in progress (seeking early feedback)
- Blocked on external dependency
- Architectural decisions needing discussion

Mark as "Ready for Review" when complete.

## Code Review Checklist

### For Authors

Before requesting review:
- [ ] All tests pass (`go test ./...`)
- [ ] Integration tests pass (`INTEGRATION_TESTS=1 go test ./...`)
- [ ] Race detector clean (`go test ./... -race`)
- [ ] Linters pass (`task lint`)
- [ ] Documentation updated (godoc, markdown)
- [ ] Commit messages follow convention
- [ ] PR description complete
- [ ] Self-reviewed diff on GitHub

### For Reviewers

Check for:
- [ ] **Correctness**: Does it work? Are tests comprehensive?
- [ ] **Architecture**: Follows entity-processor-graph pattern?
- [ ] **Error Handling**: Uses WrapFatal/WrapTransient/WrapInvalid?
- [ ] **Testing**: Real dependencies (testcontainers), not mocks?
- [ ] **Concurrency**: Proper goroutine cleanup?
- [ ] **Logging**: Structured logging (slog)?
- [ ] **Documentation**: Exported types documented?
- [ ] **Performance**: No obvious bottlenecks?
- [ ] **Security**: Input validation? No injection risks?
- [ ] **Readability**: Clear, maintainable code?

## Review Process

### Timeline

- **Initial review**: Within 2 business days
- **Follow-up reviews**: Within 1 business day
- **Merge**: After approval + CI passes

### Feedback Categories

**Required Changes** (blocking):
- Bugs or correctness issues
- Security vulnerabilities
- Architecture violations
- Missing tests

**Suggestions** (non-blocking):
- Style improvements
- Alternative approaches
- Performance optimizations
- Future refactoring ideas

### Addressing Feedback

```bash
# Make changes
git add .
git commit -m "refactor(issue): use compiled regex for performance"
git push

# Comment on review thread
# Re-request review when ready
```

### Approval

- **Required**: 1 approval from maintainer
- **CI must pass**: All tests + linters
- **Merge strategy**: Squash and merge

## Testing Requirements

### Unit Tests

Required for:
- All new functions
- Bug fixes (regression test)
- Edge cases

```go
func TestExtractReferences(t *testing.T) {
    // Arrange
    // Act
    // Assert
}
```

### Integration Tests

Required for:
- New components
- Message flow changes
- External integrations

```go
func TestIssueProcessor_Integration(t *testing.T) {
    if testing.Short() {
        t.Skip("integration test")
    }
    // Use testcontainers...
}
```

### E2E Tests

Required for:
- New workflows
- Multi-component features

See `test/integration/` for examples.

### Coverage

**Not a hard requirement**, but:
- Critical paths must be tested
- Edge cases should be tested
- Aim for quality over quantity

## Documentation Requirements

### Code Documentation

**Required**:
- Package doc.go for new packages
- Godoc for all exported types/functions/constants
- Complex algorithms should have inline comments

**Example**:
```go
// Package decision provides ADR processing for SemMem.
//
// The DecisionProcessor monitors ADR files and creates decision
// entities in the semantic graph.
package decision

// Processor processes architectural decision records.
type Processor struct { ... }

// ExtractReferences parses decision body and extracts references
// to specs, issues, and other decisions.
func (p *Processor) ExtractReferences(...) { ... }
```

### Markdown Documentation

Update when:
- Architecture changes
- New features added
- Configuration changes
- Workflow changes

Affected docs might include:
- README.md
- DEVELOPER_WORKFLOW.md
- BEST_PRACTICES.md
- USER_GUIDE.md

## Issue Tracking

### Using bd (Current)

```bash
# Claim work
bd update semstreams-abc --status in_progress

# Link to PR
bd update semstreams-abc --notes "PR: https://github.com/c360/semstreams/pull/123"

# Close when merged
bd close semstreams-abc --reason "Merged in PR #123"
```

### Syncing with GitHub

**Manual** (for now):
1. Create GitHub issue for visibility
2. Link in bd: `bd update --external-ref "GH-123"`
3. Close both when merged

**Future**: SemMem Phase 5 will automate this.

## Common Scenarios

### Adding a New Processor

1. Create package: `processor/myprocessor/`
2. Implement processor interface
3. Add doc.go
4. Write unit tests
5. Write integration test
6. Register in `componentregistry/register.go`
7. Add example config to `configs/`
8. Update documentation

### Adding GraphQL Query

1. Update schema: `output/graphql/schema.graphqls`
2. Regenerate: `cd output/graphql && go run github.com/99designs/gqlgen generate`
3. Implement resolver: `output/graphql/resolvers.go`
4. Write test
5. Update docs

### Adding MCP Tool

1. Define in `output/mcp/registry.go`
2. Implement handler: `output/mcp/handlers.go`
3. Write test
4. Update docs

### Fixing a Bug

1. Create test reproducing bug
2. Verify test fails
3. Fix bug
4. Verify test passes
5. Add regression test if needed

## Style Guide

### Go Code

- Follow standard Go conventions
- Use `gofmt` (automatic)
- Keep functions small (< 50 lines)
- Avoid clever code - prefer clear code
- Use descriptive names

### Markdown

- Use ATX headers (`#` not underlines)
- Code blocks with language: ` ```go`
- Line length < 120 chars
- No trailing whitespace

### Commit Messages

- 50 char subject line
- Imperative mood ("add" not "added")
- Body wraps at 72 chars
- Reference issues: "Closes semstreams-abc"

## Getting Help

### Before Asking

1. Check [DEVELOPER_WORKFLOW.md](./DEVELOPER_WORKFLOW.md)
2. Check [BEST_PRACTICES.md](./BEST_PRACTICES.md)
3. Search existing issues: `bd list | grep keyword`
4. Search GitHub issues/PRs

### Where to Ask

- **GitHub Issues**: Bug reports, feature requests
- **bd Issues**: Task tracking
- **PR Comments**: Code-specific questions
- **Slack/Discord**: Quick questions, pair programming

### Opening Issues

**Bug Reports**:
```
Title: IssueProcessor crashes on nil Body

Steps to reproduce:
1. Create issue with empty body
2. Publish to processor
3. Processor crashes with nil pointer

Expected: Handle empty body gracefully
Actual: Panic: nil pointer dereference

Environment:
- Go version: 1.22.0
- OS: macOS 14.0
- SemMem commit: abc123
```

**Feature Requests**:
```
Title: Add semantic search to GraphQL queries

Problem: Can't find similar specs/issues
Proposed Solution: Add similarity search using embeddings
Alternative: Full-text search (less accurate)
Use Case: "Find specs similar to this one"
```

## Quality Standards

### Must Have

- [ ] Tests (unit + integration where applicable)
- [ ] Linters pass
- [ ] Documentation (code + markdown)
- [ ] Error handling (proper classification)
- [ ] No panics in production code

### Should Have

- [ ] Performance considerations
- [ ] Concurrency safety (if applicable)
- [ ] Graceful degradation
- [ ] Logging (structured with slog)
- [ ] Metrics (if applicable)

### Nice to Have

- [ ] Benchmarks (for performance-critical code)
- [ ] Examples in godoc
- [ ] Diagrams in documentation

## Recognition

Contributors are recognized in:
- Git commit history
- Release notes
- Project README (major contributions)

## License

By contributing, you agree that your contributions will be licensed under the same license as the SemStreams project.

## Questions?

- **Docs**: Start with [DEVELOPER_WORKFLOW.md](./DEVELOPER_WORKFLOW.md)
- **Patterns**: See [BEST_PRACTICES.md](./BEST_PRACTICES.md)
- **Architecture**: See [DESIGN_DECISIONS.md](./DESIGN_DECISIONS.md)
- **Issues**: Use `bd list`
- **Help**: Ask in project Slack/Discord

Thank you for contributing to SemMem! 🎉

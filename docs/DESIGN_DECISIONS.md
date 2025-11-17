# SemMem Design Decisions

**Purpose**: Document architectural choices and their rationale
**Last Updated**: 2025-11-12

## Overview

This document explains **why** SemMem is built the way it is. Each decision includes:
- The problem we were solving
- Alternatives considered
- Trade-offs
- Current decision
- Future considerations

## Core Architecture Decisions

### 1. Event-Driven with NATS JetStream

**Decision**: Use NATS JetStream for all inter-component communication

**Problem**:
- Components need to communicate asynchronously
- Want to avoid tight coupling between components
- Need message persistence and replay capability
- Must support distributed deployment

**Alternatives Considered**:

| Option | Pros | Cons | Decision |
|--------|------|------|----------|
| **NATS JetStream** | Lightweight, fast, message persistence, Go-native | Operational complexity | ✅ **Chosen** |
| RabbitMQ | Mature, feature-rich, battle-tested | Heavy, complex setup | ❌ Rejected |
| Kafka | Excellent for high-throughput streams | Overengineered for our scale | ❌ Rejected |
| Redis Streams | Simple, familiar | Not designed for messaging | ❌ Rejected |
| Direct function calls | Simple, fast | Tight coupling, no replay | ❌ Rejected |

**Why NATS?**:
- **Lightweight**: ~15MB binary, minimal resources
- **Fast**: Microsecond latencies
- **Simple**: Easy to run locally (Docker) and deploy
- **Go-native**: Excellent Go client library
- **JetStream**: Message persistence for replay/debugging
- **Subjects**: Hierarchical routing (semmem.entities.spec.*)
- **Proven**: Used by SemStreams core

**Trade-offs**:
- **Operational complexity**: Must run NATS server
- **Debugging**: Async flow harder to trace than synchronous
- **Learning curve**: Team must understand pub/sub patterns

**Future Considerations**:
- Could support other transports via adapter pattern
- JetStream KV might replace some direct storage needs
- NATS 2.x federation for distributed deployments

### 2. Entity-Processor-Graph Pattern

**Decision**: All data flows through consistent three-stage pipeline

```
Input → Processor → GraphProcessor
(events)  (parse)    (store graph)
```

**Problem**:
- Need consistent architecture across different entity types
- Want to separate concerns (parsing vs storage)
- Must support future entity types without redesign

**Alternatives Considered**:

| Option | Pros | Cons | Decision |
|--------|------|------|----------|
| **Three-stage pipeline** | Separation of concerns, extensible | More components | ✅ **Chosen** |
| Monolithic processor | Simple, fast | Tightly coupled, hard to extend | ❌ Rejected |
| Direct to storage | Fastest | No transformation layer | ❌ Rejected |
| Multi-hop processing | Flexible | Complex, hard to reason about | ❌ Rejected |

**Why Three Stages?**:
1. **Input**: Monitors external sources (filesystem, GitHub API)
   - Emits raw events
   - Single responsibility: detection
   - Reusable (FileWatcher works for specs, docs, ADRs)

2. **Processor**: Parses and extracts semantics
   - Domain-specific logic (parse spec frontmatter, extract references)
   - Stateless transformation
   - Testable in isolation

3. **GraphProcessor**: Stores in semantic graph
   - Reusable across all entity types
   - Handles graph operations (nodes, edges, queries)
   - Provided by SemStreams core

**Benefits**:
- Clear boundaries and responsibilities
- Easy to test each stage independently
- Add new entity types by implementing processor only
- Swap storage without changing processors

**Trade-offs**:
- More components to manage
- Latency from async hops (typically < 100ms)
- Debugging requires tracing through pipeline

### 3. Testcontainers (Not Mocks)

**Decision**: Use real dependencies in integration tests

**Problem**:
- Need confidence that components work together
- Mocks can give false positives
- Want to catch real integration bugs

**Alternatives Considered**:

| Option | Pros | Cons | Decision |
|--------|------|------|----------|
| **Testcontainers** | Real behavior, catches integration bugs | Slower, requires Docker | ✅ **Chosen** |
| Mock interfaces | Fast, no external dependencies | Tests mock behavior, not real | ❌ Rejected |
| In-memory fake | Faster than containers | Still fake behavior | ❌ Rejected |
| Shared test instance | Fast, reusable | State pollution between tests | ❌ Rejected |

**Why Testcontainers?**:
- **Real NATS**: Tests actual message flow
- **Real semembed**: Tests actual embeddings
- **Confidence**: If tests pass, production will work
- **No test doubles**: Don't need to maintain mocks
- **Isolated**: Each test gets clean environment

**Example**:
```go
func TestIssueProcessor_Integration(t *testing.T) {
    // Real NATS via testcontainers
    natsContainer := testcontainers.StartNATS(t)
    natsClient := natsclient.NewClient(natsContainer.URL())

    // Test actual behavior
    processor := NewProcessor(config, ComponentDependencies{
        NATSClient: natsClient,
    })
    // ...
}
```

**Trade-offs**:
- **Slower**: 2-5 seconds per test vs milliseconds
- **Docker required**: Developers must have Docker running
- **Resource usage**: More CPU/memory during tests

**Mitigation**:
- Use `testing.Short()` to skip integration tests in quick runs
- Shared NATS client in `test/nats_helper.go` for faster tests
- Run unit tests frequently, integration tests pre-commit

**Future Considerations**:
- Reusable test fixtures across tests
- Parallel test execution with isolated containers
- CI optimization (container caching)

### 4. Spec-Kit Integration (Transparent Workflow)

**Decision**: Automatically detect and process spec-kit task checklists

**Problem**:
- Spec-kit generates task checklists but has no issue tracker
- Manual task-to-issue creation is tedious and error-prone
- Want seamless workflow: spec → task → graph

**Alternatives Considered**:

| Option | Pros | Cons | Decision |
|--------|------|------|----------|
| **Automatic detection** | Transparent, no manual work | Tight coupling to spec-kit | ✅ **Chosen** |
| Manual issue creation | User control, flexible | Tedious, error-prone | ❌ Rejected |
| Spec-kit plugin | Clean separation | Requires spec-kit changes | ❌ Not feasible |
| Webhook integration | Decoupled | Complex setup, not transparent | ❌ Rejected |

**Why Automatic Detection?**:
- **Transparent**: Works without user intervention
- **Traceable**: Full spec → task → issue → PR traceability
- **Semantic**: Tasks become entities in graph
- **Queryable**: "Show me incomplete tasks for this spec"

**Implementation** (Phase 5):
```
FileWatcher monitors: .specify/specs/*/checklists/*.md
TaskProcessor parses:   - [ ] Task description
                       - [x] Completed task
Creates TaskEntity with:
  - parent spec relationship
  - blocked_by dependencies
  - optional GitHub issue sync
```

**Trade-offs**:
- **Coupling**: Assumes spec-kit directory structure
- **Format dependency**: Breaks if spec-kit changes format
- **Ambiguity**: How to handle deleted tasks?

**Mitigation**:
- Support multiple checklist formats (extensible parser)
- Configuration for custom task file patterns
- Clear documentation on expected format

### 5. GraphQL for Queries (Not REST)

**Decision**: Use GraphQL as primary query interface

**Problem**:
- Semantic queries need related entities (specs + dependencies + issues + PRs)
- REST requires multiple round-trips
- Want flexible queries without backend changes

**Alternatives Considered**:

| Option | Pros | Cons | Decision |
|--------|------|------|----------|
| **GraphQL** | Flexible queries, single round-trip, strong typing | Learning curve | ✅ **Chosen** |
| REST | Simple, familiar | Multiple requests, over-fetching | ❌ Rejected |
| gRPC | Fast, strongly typed | Complex, not browser-friendly | ❌ Rejected |
| Custom query DSL | Tailored to needs | Reinventing wheel | ❌ Rejected |

**Why GraphQL?**:
- **Relational queries**: Natural fit for graph data
```graphql
query {
  spec(id: "auth") {
    title
    dependencies { title status }
    implementedBy { number state }
  }
}
```
- **Single request**: Get all related data at once
- **Introspection**: Schema is self-documenting
- **Typed**: Strong typing catches errors early
- **Tooling**: GraphQL Playground for exploration

**Trade-offs**:
- **Complexity**: More complex than REST
- **Performance**: Resolver N+1 problem (solved with dataloaders)
- **Caching**: Harder than REST (mitigated with Apollo)

**Future Considerations**:
- GraphQL subscriptions (real-time updates)
- Federation (split schema across services)
- Persisted queries (performance optimization)

### 6. MCP for AI Agents (Not Custom Protocol)

**Decision**: Implement Model Context Protocol for AI agent access

**Problem**:
- Want AI agents (Claude, etc.) to query semantic graph
- Custom protocol requires client implementations
- Need standardized tool interface

**Alternatives Considered**:

| Option | Pros | Cons | Decision |
|--------|------|------|----------|
| **MCP** | Standard protocol, Claude support | Newer protocol | ✅ **Chosen** |
| Custom JSON-RPC | Full control | Must implement clients | ❌ Rejected |
| GraphQL only | Reuse existing API | Not agent-optimized | ❌ Rejected |
| OpenAI function calling | Claude supports it | Not designed for context | ❌ Rejected |

**Why MCP?**:
- **Standard**: Anthropic's official protocol
- **Context-focused**: Designed for semantic context
- **Tool-based**: Natural fit for SemMem operations
- **Claude integration**: Works with Claude Desktop out-of-box

**Example Tool**:
```javascript
semmem_list_tasks({
  status: "open",
  blocked: false,
  spec_id: "auth"
})
```

**Trade-offs**:
- **New protocol**: Less mature than OpenAPI
- **Limited support**: Currently Claude-focused
- **JSON-RPC over stdio**: Not HTTP (different deployment)

**Future Considerations**:
- MCP server over HTTP (in addition to stdio)
- Support for other MCP clients (not just Claude)
- Resource endpoints (not just tools)

### 7. SemMem Replaces bd (Not Coexists)

**Decision**: SemMem replaces bd for semstreams development (Phase 5+)

**Problem**:
- bd is great for solo projects but limited for teams
- Don't want to maintain two issue trackers
- SemMem provides superset of bd functionality

**Alternatives Considered**:

| Option | Pros | Cons | Decision |
|--------|------|------|----------|
| **Replace bd** | One tool, semantic graph benefits | Must wait for Phase 5 | ✅ **Chosen** |
| Keep both | Flexibility, no migration | Confusion, duplication | ❌ Rejected |
| bd compatibility layer | Smooth transition | Complexity, maintenance burden | ❌ Rejected |
| bd plugin for SemMem | Best of both | Complex integration | ❌ Maybe future |

**Why Replace?**:
- **Semantic graph**: SemMem provides traceability bd can't
- **Team collaboration**: SemMem is distributed (bd is local SQLite)
- **Query power**: GraphQL/MCP vs text search
- **Transparency**: Spec-kit integration automatic
- **Clean transition**: No compatibility layer to maintain

**Current State** (Phases 0-4):
- Use bd for task tracking
- SemMem doesn't have task tracking yet

**Phase 5 Complete**:
- SemMem can track tasks from spec-kit
- Switch our development to SemMem
- bd remains useful for solo projects (not deprecated)

**No Compatibility Layer**:
- Different query interfaces (bd CLI vs GraphQL/MCP)
- Different storage (SQLite vs semantic graph)
- Clean cutover when ready

**Trade-offs**:
- **Can't use bd features**: Until Phase 5 is done
- **Learning curve**: Team learns new query interface
- **Operational**: Must run SemMem infrastructure

## Implementation Patterns

### 8. Error Classification (Semantic Errors)

**Decision**: Classify errors as Fatal, Transient, or Invalid

**Problem**:
- Need to distinguish retry-able from permanent errors
- Want clear error handling strategy
- Must support error wrapping for context

**Why Classify?**:
```go
// Fatal: Programming error (never retry)
errors.WrapFatal(err, "Component", "Method", "action")

// Transient: Temporary (can retry)
errors.WrapTransient(err, "Component", "Method", "action")

// Invalid: Bad input (fix input, then retry)
errors.WrapInvalid(err, "Component", "Method", "action")
```

**Benefits**:
- **Retry logic**: Automatically retry transient failures
- **Debugging**: Know if bug or environment issue
- **Monitoring**: Alert on fatal errors differently

### 9. Structured Logging (slog)

**Decision**: Use Go's standard `log/slog` package

**Why slog?**:
- Standard library (Go 1.21+)
- Structured logging (key-value pairs)
- Performance (zero-allocation)
- Leveled (Debug, Info, Warn, Error)

```go
logger.Info("Processing issue",
    "issue_number", issue.Number,
    "references", len(relationships))
```

**Not**:
- logrus (external dependency, slower)
- zap (complex API, over-engineered)
- fmt.Printf (unstructured, hard to parse)

## Future Design Decisions

### Phase 3: Code Context

**Open Question**: How to parse and link code?
- **Option A**: AST parsing (accurate, Go-specific)
- **Option B**: LSP integration (language-agnostic)
- **Option C**: Tree-sitter (balanced, multi-language)

**Decision**: TBD during Phase 3 planning

### Phase 6+: Federation

**Open Question**: How to federate across organizations?
- **Option A**: NATS supercluster (simple)
- **Option B**: Activity Streams 2.0 (standard)
- **Option C**: Custom federation protocol

**Decision**: TBD, depends on adoption

## Trade-Offs Summary

| Decision | Benefit | Cost | Mitigation |
|----------|---------|------|------------|
| NATS | Decoupling, scalability | Operational complexity | Docker Compose, good docs |
| Entity-Processor-Graph | Extensibility, testability | More components | Clear patterns |
| Testcontainers | Real behavior tested | Slower tests | Skip with `-short` |
| Spec-kit integration | Transparent workflow | Format coupling | Extensible parser |
| GraphQL | Flexible queries | Learning curve | Playground, docs |
| MCP | AI agent access | New protocol | Standard (Anthropic) |
| Replace bd | Semantic graph benefits | Must wait for Phase 5 | bd works today |

## Lessons Learned

**What Worked**:
- Entity-processor-graph pattern scales well
- Testcontainers caught many integration bugs
- NATS subjects provide excellent routing
- GraphQL flexibility valuable for evolving schema

**What We'd Change**:
- Start with testcontainers from day 1 (not added later)
- Document architectural decisions sooner
- Plan Phase 5 (task tracking) earlier

## Related Documentation

- [STRATEGIC_VISION.md](./STRATEGIC_VISION.md) - Why SemMem exists
- [BEST_PRACTICES.md](./BEST_PRACTICES.md) - Implementation patterns
- [DEVELOPER_WORKFLOW.md](./DEVELOPER_WORKFLOW.md) - Development process
- [CONTRIBUTING.md](./CONTRIBUTING.md) - Contribution guidelines

## Summary

SemMem's architecture prioritizes:
1. **Extensibility**: Easy to add entity types (processors)
2. **Testability**: Real dependencies, comprehensive tests
3. **Transparency**: Spec-kit integration automatic
4. **Query Power**: GraphQL + MCP for flexible access
5. **Team Scale**: From bd (solo) to SemMem (teams)

Every decision balances immediate needs with future growth, choosing proven patterns over premature optimization.

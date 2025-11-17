# SemMem: Semantic Memory for Development Context

**Status**: Phase 2 Complete - GitHub Integration Operational
**Version**: 0.2.0
**License**: Same as SemStreams parent project

SemMem (Semantic Memory) is a semantic issue tracking and context management system built on SemStreams. It creates a living knowledge graph of specifications, issues, PRs, decisions, and code context with full traceability.

## What SemMem Provides

- **Semantic Issue Tracking**: Full traceability from spec → task → issue → PR → code
- **Spec-Kit Integration**: Transparent workflow support for spec-driven development
- **GraphQL API**: Flexible queries across entities and relationships
- **GraphRAG Search**: Hierarchical community detection with local/global search
- **MCP Server**: AI agent access (Claude Desktop integration)
- **GitHub Sync**: Automatic issue, discussion, and PR tracking
- **Real-Time Updates**: Event-driven architecture with NATS JetStream

## Quick Start

**For End Users** (using SemMem in your project):
- See [USER_GUIDE.md](./docs/USER_GUIDE.md) for installation and configuration

**For Contributors** (developing SemMem itself):
- See [DEVELOPER_WORKFLOW.md](./docs/DEVELOPER_WORKFLOW.md) for setup and TDD workflow

**For Understanding SemMem**:
- See [STRATEGIC_VISION.md](./docs/STRATEGIC_VISION.md) for the "why" and positioning

## Documentation

### User Documentation
- **[USER_GUIDE.md](./docs/USER_GUIDE.md)** - How to install, configure, and use SemMem
- **[SPEC_KIT_INTEGRATION.md](./docs/SPEC_KIT_INTEGRATION.md)** - Spec-kit workflow integration

### Developer Documentation
- **[STRATEGIC_VISION.md](./docs/STRATEGIC_VISION.md)** - Mission, positioning, and roadmap
- **[DEVELOPER_WORKFLOW.md](./docs/DEVELOPER_WORKFLOW.md)** - Development setup and TDD cycle
- **[BEST_PRACTICES.md](./docs/BEST_PRACTICES.md)** - Coding patterns and conventions
- **[CONTRIBUTING.md](./docs/CONTRIBUTING.md)** - How to contribute (PRs, reviews, style)
- **[DESIGN_DECISIONS.md](./docs/DESIGN_DECISIONS.md)** - Architecture rationale and trade-offs

## Key Features

### Event-Driven Architecture
Built on SemStreams' NATS JetStream messaging with three-stage pipeline:
```
Input → Processor → GraphProcessor
(events)  (parse)    (store graph)
```

### Entity Types
- **Spec**: Specification documents with frontmatter and dependencies
- **Doc**: Documentation files with cross-references
- **Issue**: GitHub issues with spec/PR relationships
- **Discussion**: GitHub discussions with Q&A threads
- **PullRequest**: PRs with issue links and code changes
- **Community**: Hierarchical entity clusters for GraphRAG search
- **Code**: Code elements (packages, types, functions) - Phase 3
- **Decision**: Architectural Decision Records - Phase 4

### Relationship Tracking
- Specs depend on specs
- Issues implement specs
- PRs fix issues
- Decisions supersede decisions
- Full traceability graph

### Query Interfaces
- **GraphQL**: Flexible relational queries (Playground at `:8091/graphql`)
- **MCP**: JSON-RPC tools for AI agents (Claude Desktop integration)

### GraphRAG Search
Built-in graph retrieval-augmented generation with hierarchical community detection:
- **Community Detection**: Label Propagation Algorithm creates entity clusters
- **Local Search**: Fast, focused search within an entity's community context
- **Global Search**: Comprehensive search across community summaries
- **Progressive Summarization**: Statistical (TF-IDF) + async LLM enhancement
- **Multi-Level Hierarchy**: Query at different abstraction levels (0=finest, higher=broader)

**Storage Architecture** (Edge-Optimized, Progressive Enhancement):
- **Entity States**: NATS KV bucket `ENTITY_STATES` (not Pinecone/Weaviate)
- **Community Index**: NATS KV bucket `COMMUNITY_INDEX` (not Neo4j/TigerGraph)
- **Embeddings**: BM25 (pure Go) by default, HTTP embedder optional enhancement
- **Community Summaries**: Statistical (TF-IDF + Label Propagation) always, async LLM enhancement if available
- **Graph Edges**: In-memory with NATS KV persistence
- **Unified Stack**: Everything on NATS JetStream for distributed edge deployment

**Progressive Enhancement Pattern:**
SemStreams works WITHOUT external dependencies but enhances results when available:
- **BM25 → HTTP Embedder**: Lexical search always works, neural embeddings enhance accuracy
- **Statistical Summary → LLM Summary**: Label propagation always generates summaries, async LLM enrichment improves quality
- **No external services required**: Full functionality with zero-dependency pure Go implementation

Unlike typical GraphRAG (requires Pinecone + Neo4j + S3 + LLM API), SemStreams:
- **Works Offline**: All core features available without internet
- **Edge Deployment**: Run on resource-constrained devices
- **Distributed-First**: Built-in replication and failover via NATS
- **Optional Enhancement**: Add HTTP embedder/LLM for better results when resources allow

## Directory Structure

```
semmem/
├── cmd/
│   └── semmem/              # Main binary
├── input/
│   ├── filewatcher/         # FileWatcher component
│   └── github/              # GitHub sync (Issues, Discussions, PRs)
├── processor/
│   ├── spec/                # SpecProcessor (frontmatter + refs)
│   ├── docs/                # DocsProcessor (markdown links)
│   ├── issue/               # IssueProcessor (spec refs, PR links)
│   ├── discussion/          # DiscussionProcessor (issue refs)
│   ├── pr/                  # PRProcessor (issue fixes, code changes)
│   └── decision/            # DecisionProcessor (ADRs) - Phase 4
├── output/
│   ├── graphql/             # GraphQL server
│   └── mcp/                 # MCP server
├── entity/                  # Entity type definitions
├── vocabulary/              # SemMem ontology (IRIs, predicates)
├── componentregistry/       # Component registration
├── configs/                 # Example configurations
├── test/                    # Integration tests and fixtures
└── docs/                    # Documentation
```

## SemMem vs bd (Beads)

| Feature | bd | SemMem |
|---------|-------|--------|
| **Use Case** | Solo projects | Team collaboration |
| **Storage** | Local SQLite | Distributed (NATS + graph) |
| **Queries** | CLI text search | GraphQL + MCP |
| **Relationships** | Dependencies only | Full semantic graph |
| **Integration** | Manual sync | Automatic (GitHub, spec-kit) |
| **AI Access** | None | MCP server (Claude) |
| **Scale** | Single developer | Distributed teams |

**Relationship**: bd is lightweight scaffolding for solo work. SemMem is the team-scale semantic layer. Clean replacement when Phase 5 (task tracking) is complete.

See [STRATEGIC_VISION.md](./docs/STRATEGIC_VISION.md#semmem-vs-bd) for detailed comparison.

## Development Phases

### ✅ Phase 0: Foundation (Complete)
- Directory structure, dependencies, component registry
- Main binary, configuration, testing infrastructure

### ✅ Phase 1: Core Infrastructure (Complete)
- FileWatcher + SpecProcessor + DocsProcessor
- GraphQL server with relational queries
- MCP server with basic tools
- Spec files → Entity graph

### ✅ Phase 2: GitHub Integration (Complete)
- GitHub Issues, Discussions, and PRs sync
- Relationship extraction (implements, fixes, references)
- Complete workflow tracking (spec → discussion → issue → PR)
- Integration tests with real GitHub fixtures

### 🚧 Phase 3: Code Context (Planned)
- Code analysis (Go AST parsing)
- Code → spec relationships
- PR → code change tracking
- Package/type/function entities

### 🚧 Phase 4: Decision Tracking (Planned)
- ADR parsing and entity creation
- Decision impact analysis
- Architectural choice explanation
- Decision supersession tracking

### 🚧 Phase 5: Task Management (Planned)
- Spec-kit task checklist detection
- TaskEntity creation from checklists
- GitHub issue sync (bidirectional)
- Replace bd for SemStreams development

## Usage

### Start SemMem Server

```bash
# With configuration file
semmem --config configs/semmem-dev.json

# With MCP for Claude Desktop
semmem --mcp --config configs/semmem-dev.json
```

### Example Queries

**GraphQL** (http://localhost:8091/graphql):
```graphql
# Entity queries with relationships
query {
  spec(id: "org.semmem.specs.auth") {
    title
    dependencies { title }
    implementedBy { number title state }
  }
}

# GraphRAG: Local search (fast, focused)
query {
  localSearch(
    entityID: "org.semmem.specs.auth"
    query: "security vulnerabilities"
    level: 1
  ) {
    ... on Spec { title }
    ... on Issue { number title }
    ... on Discussion { title category }
  }
}

# GraphRAG: Global search (comprehensive)
query {
  globalSearch(
    query: "authentication implementation patterns"
    level: 2
    maxCommunities: 5
  ) {
    ... on Spec { title status }
    ... on PullRequest { number title state }
  }
}

# Community information
query {
  entityCommunity(
    entityID: "org.semmem.specs.auth"
    level: 1
  ) {
    id
    level
    members
    summary
    keywords
  }
}
```

**MCP** (via Claude):
```
Show me all open issues that implement the auth spec
```

See [USER_GUIDE.md](./docs/USER_GUIDE.md) for complete usage documentation.

## Configuration

Configuration files in `configs/` directory:
- `semmem-dev.json`: Local development (FileWatcher only)
- `semmem-github.json`: Full GitHub integration
- `semmem-minimal.json`: Minimal testing config

Example configuration:
```json
{
  "nats_url": "nats://localhost:4222",
  "components": [
    {
      "type": "filewatcher",
      "config": {
        "watch_paths": ["docs/specs"],
        "patterns": ["*.md"],
        "output_subject": "semmem.file_events.specs"
      }
    },
    {
      "type": "spec_processor",
      "config": {
        "input_subject": "semmem.file_events.specs",
        "output_subject": "semmem.entities.specs"
      }
    },
    {
      "type": "graphql",
      "config": {
        "http_port": 8091,
        "playground": true
      }
    }
  ]
}
```

See [USER_GUIDE.md](./docs/USER_GUIDE.md#configuration-guide) for full configuration reference.

## Building

```bash
# Build binary
go build -o semmem ./cmd/semmem

# Install globally
go install ./cmd/semmem
```

## Testing

```bash
# Unit tests (fast, no external dependencies)
go test ./... -short

# Full test suite (includes integration tests with testcontainers)
go test ./...

# Integration tests only (requires Docker)
INTEGRATION_TESTS=1 go test ./...

# With race detector
go test ./... -race

# With coverage
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

See [DEVELOPER_WORKFLOW.md](./docs/DEVELOPER_WORKFLOW.md#testing-strategy) for testing philosophy.

## Contributing

We welcome contributions! Please see:
1. [CONTRIBUTING.md](./docs/CONTRIBUTING.md) - How to contribute (setup, PRs, reviews)
2. [DEVELOPER_WORKFLOW.md](./docs/DEVELOPER_WORKFLOW.md) - Development cycle and TDD
3. [BEST_PRACTICES.md](./docs/BEST_PRACTICES.md) - Coding patterns and standards

**Quick Start for Contributors**:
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

**Issue Tracking**: We use [bd (beads)](https://github.com/steveyegge/beads) for development:
```bash
bd ready              # Show unblocked work
bd show semstreams-xyz  # View issue details
```

Documentation work tracked in issue: **semstreams-vfle**

## Architecture Highlights

### Entity-Processor-Graph Pattern
Every entity type follows consistent pipeline:
1. **Input**: Monitors source (filesystem, GitHub API)
2. **Processor**: Parses and extracts semantics
3. **GraphProcessor**: Stores in semantic graph (SemStreams core)

### Real Dependencies (Not Mocks)
All integration tests use testcontainers with real NATS, real semembed. Tests validate actual production behavior.

### Error Classification
Semantic error handling with `WrapFatal`, `WrapTransient`, `WrapInvalid` from semstreams/errors. See [BEST_PRACTICES.md](./docs/BEST_PRACTICES.md#error-handling).

### NATS JetStream
Message-based communication between components. Hierarchical subjects: `semmem.entities.spec.*`, `semmem.relationships.*`

See [DESIGN_DECISIONS.md](./docs/DESIGN_DECISIONS.md) for architecture rationale.

## Getting Help

- **GitHub Issues**: Bug reports and feature requests
- **GitHub Discussions**: Questions and community support
- **Documentation**: Start with [STRATEGIC_VISION.md](./docs/STRATEGIC_VISION.md)
- **Slack/Discord**: Quick questions (if available)

## License

Same as SemStreams parent project.

---

**Current Status**: Phase 2 complete. All tests passing (15/15 packages). GraphQL API operational. MCP server functional. Ready for Phase 3 (Code Context) planning.

# SemMem Strategic Vision

**Status**: Active
**Last Updated**: 2025-11-12

## Mission

SemMem provides **semantic issue and task tracking** with full workflow traceability for teams building complex software systems. It replaces lightweight local tools (like bd) with a distributed semantic graph that connects specifications, tasks, issues, pull requests, code, and decisions.

## The Problem

Modern software development involves tracking relationships across multiple systems:
- Specifications in markdown files
- Tasks in checklists (spec-kit, manual)
- Issues in GitHub
- Pull requests linking to issues
- Code implementing features
- Architectural decisions explaining choices

**Traditional tools** (JIRA, Linear, GitHub Issues, bd) treat these as flat lists. They can't answer:
- "Which specs have no implementation?"
- "Show me the complete workflow: spec → task → issue → PR → code"
- "What breaks if I change this decision?"
- "Which tasks are blocked by incomplete specs?"

**SemMem solves this** by maintaining a semantic graph with full traceability.

## What SemMem Provides

### 1. Semantic Issue/Task Tracking

Unlike flat issue trackers, SemMem understands **relationships**:

```
Spec: "JWT Authentication"
  ├─ dependsOn → Spec: "User Authentication"
  ├─ implementedBy → Task: "Create token endpoint"
  │   └─ closes → Issue #42
  │       └─ fixedBy → PR #123
  │           └─ modifies → Code: pkg/auth/jwt.go
  └─ supersededBy → Decision: ADR-007
```

### 2. Transparent Spec-Kit Integration

[Spec-kit](https://github.com/github/spec-kit) generates task checklists in `.specify/specs/*/checklists/*.md`:

```markdown
## Implementation Tasks
- [ ] Create JWT token generation endpoint
- [ ] Implement token validation middleware
- [ ] Add token refresh logic
```

**SemMem automatically**:
1. Detects task checklist files
2. Parses checkbox tasks
3. Creates TaskEntity in semantic graph
4. Links Task → Spec (parent relationship)
5. Optionally syncs to GitHub issues
6. Updates checkboxes when work is done

**No manual issue creation needed.** The workflow is transparent.

### 3. Query Layer

Access the semantic graph via:

**GraphQL API**:
```graphql
query {
  spec(id: "org.semmem.docs.specs.auth") {
    title
    dependencies { title status }
    implementedBy { number state }
    tasks(status: "open") { title blocked_by }
  }
}
```

**MCP Tools** (for Claude, other AI agents):
```javascript
semmem_list_tasks({ status: "open", blocked: false })
semmem_trace_workflow({ entity_id: "spec:auth" })
semmem_get_spec({ name: "auth", include_dependencies: true })
```

**Direct Queries**:
```bash
# Future: SemMem CLI (replaces bd for our development)
semmem task list --status open --unblocked
semmem task show task-42
semmem spec trace auth
```

### 4. Team Collaboration

Unlike bd (local SQLite), SemMem provides:
- Distributed semantic graph (NATS + graph storage)
- Real-time updates (GraphQL subscriptions)
- Multi-user access (GraphQL/MCP APIs)
- GitHub integration (optional issue sync)
- Traceability (who, what, when, why)

## Strategic Positioning

### SemMem vs. bd

| Feature | bd (Solo Projects) | SemMem (Team Projects) |
|---------|-------------------|------------------------|
| Storage | Local SQLite | Distributed graph (NATS) |
| Relationships | Flat dependencies | Semantic graph |
| Collaboration | Single developer | Multi-user (GraphQL/MCP) |
| Traceability | Issue-level | Full workflow (spec→code) |
| GitHub Integration | Basic sync | Bidirectional with entities |
| Queries | Text search | Semantic graph traversal |
| Spec-kit Support | None | Transparent task tracking |
| Scale | Small projects | Enterprise teams |

**bd is excellent for**:
- Solo developers
- Small projects (< 50 issues)
- Quick task tracking without infrastructure
- Local development

**SemMem is designed for**:
- Teams (2+ developers)
- Complex projects with specs + issues + PRs
- Governance and traceability requirements
- Spec-driven development workflows
- AI agent integration (MCP)

### SemMem vs. Traditional Issue Trackers

| Feature | JIRA/Linear | GitHub Issues | SemMem |
|---------|-------------|---------------|---------|
| Semantic Relationships | ❌ | ❌ | ✅ |
| Spec Tracking | ❌ | ❌ | ✅ |
| Code Traceability | ❌ | Partial | ✅ |
| Decision Tracking | ❌ | ❌ | ✅ |
| Graph Queries | ❌ | ❌ | ✅ |
| Spec-kit Integration | ❌ | ❌ | ✅ |
| AI Agent Access (MCP) | ❌ | ❌ | ✅ |

## Current State

### Phase Status

**✅ Phase 0: Foundation** (Complete)
- Directory structure
- Component registry
- go.mod dependencies
- Testing infrastructure

**✅ Phase 1: Core Infrastructure** (Complete)
- FileWatcher + SpecProcessor + DocsProcessor
- GraphQL server (basic queries)
- MCP server (basic tools)
- Spec files → Entity graph

**✅ Phase 2: GitHub Integration** (Complete)
- GitHub Issues, Discussions, PRs
- Complete workflow tracking (spec → discussion → issue → PR)
- Relationship extraction
- Integration tests

**🚧 Phase 3: Code Context** (Not Started)
- Code analysis (Go AST parsing)
- Code → spec relationships
- PR → code change tracking

**🚧 Phase 4: Decision Tracking** (Partial)
- ADR parsing (processor/decision exists)
- Decision impact analysis
- Architectural choice explanation

**🚧 Phase 5: Task Tracking** ([semstreams-ajz](../../.beads/beads.base.jsonl))
- Spec-kit checklist parsing
- TaskEntity in semantic graph
- GitHub issue sync (optional)
- **This enables replacing bd for our development**

### Using bd Today

We currently use bd for task tracking during SemMem development because:
- Phase 5 (task tracking) is not yet implemented
- bd provides lightweight local tracking
- It's the right tool for solo/small teams

**Once Phase 5 is complete**:
- We switch to using SemMem for our own development
- bd remains available for solo projects
- No compatibility layer needed - clean replacement

## The Transition (bd → SemMem)

### No Compatibility Needed

We're **not building bd compatibility**. SemMem has its own query interface:
- GraphQL API (primary)
- MCP tools (AI agents)
- Future: SemMem CLI (similar to bd, but semantic)

### Clean Cutover

```
┌──────────────────────────────────────────────────┐
│ Today (Phases 0-2)                               │
│   - Use bd for task tracking                     │
│   - Build SemMem features                        │
│   - Test with real NATS/testcontainers          │
└──────────────────────────────────────────────────┘
                      │
                      ▼
┌──────────────────────────────────────────────────┐
│ Phase 5 Complete                                 │
│   - SemMem can track tasks from spec-kit        │
│   - GraphQL/MCP query interfaces ready          │
│   - Switch our development to SemMem            │
└──────────────────────────────────────────────────┘
                      │
                      ▼
┌──────────────────────────────────────────────────┐
│ Post-MVP                                         │
│   - SemMem is the issue tracker                 │
│   - bd remains useful for solo projects         │
│   - Teams get semantic traceability             │
└──────────────────────────────────────────────────┘
```

### Migration Path (Simple)

When Phase 5 is ready:

1. **SemMem starts watching** `.specify/specs/*/checklists/*.md`
2. **Task entities appear** in the semantic graph
3. **Query via GraphQL/MCP** instead of `bd list`
4. **Optionally sync** to GitHub issues
5. **bd stops being used** for semstreams development

No data migration needed. Clean start with semantic graph.

## Value Propositions

### For Solo Developers

Use bd today. When you grow into a team or need traceability, migrate to SemMem. The semantic graph provides value bd can't:
- Spec → task → issue → PR → code traceability
- Impact analysis ("what breaks if I change this?")
- Governance queries ("which specs are unimplemented?")

### For Teams

SemMem is purpose-built for team development:
- Shared semantic graph (not local SQLite)
- Real-time updates (GraphQL subscriptions)
- AI agent integration (MCP for Claude, etc.)
- Spec-driven workflow automation
- GitHub integration (external collaborators)

### For Spec-Driven Development

Spec-kit generates amazing specs and task checklists. SemMem provides:
- Automatic task tracking (no manual issue creation)
- Full workflow traceability (spec → task → issue → PR)
- Governance (which specs are incomplete?)
- AI agent queries (Claude can ask "what's blocking this spec?")

## Future Vision

SemMem will grow beyond issue tracking:

**Phase 6+**: Advanced Capabilities
- Real-time collaboration (GraphQL subscriptions)
- Advanced semantic queries (graph algorithms)
- Automated workflow suggestions
- Compliance and audit trails
- Cross-project traceability
- AI-powered impact analysis

**Standards Compliance**:
- OGC Features API (geospatial/graph interop)
- RDF/JSON-LD (semantic web compatibility)
- Activity Streams 2.0 (federated updates)

**Federation**:
- Multi-organization collaboration
- Cross-repository traceability
- Distributed semantic graphs

## Getting Started

### For New Developers

See [DEVELOPER_WORKFLOW.md](./DEVELOPER_WORKFLOW.md) for setup instructions.

### For Teams Evaluating SemMem

Wait for MVP (Phase 5 complete). Then:
1. Install SemMem with your project
2. Configure spec-kit workflow
3. Query semantic graph via GraphQL/MCP
4. Enjoy transparent task tracking with traceability

### For Contributors

See [CONTRIBUTING.md](./CONTRIBUTING.md) for development guidelines.

## Related Documentation

- [README.md](../README.md) - Project overview
- [DEVELOPER_WORKFLOW.md](./DEVELOPER_WORKFLOW.md) - Development setup and cycle
- [BEST_PRACTICES.md](./BEST_PRACTICES.md) - Design patterns and conventions
- [DESIGN_DECISIONS.md](./DESIGN_DECISIONS.md) - Architecture rationale
- [SPEC_KIT_INTEGRATION.md](./SPEC_KIT_INTEGRATION.md) - Spec-kit workflow guide

## Summary

**SemMem is semantic issue/task tracking** with full workflow traceability. It replaces lightweight tools (bd) for teams building complex systems. Transparent spec-kit integration means no manual issue creation - just write specs, generate tasks, and query the semantic graph.

**We use bd today** because Phase 5 (task tracking) isn't finished. **Once it is, we switch.** No compatibility layer, no migration pain. Just better tooling for semantic development workflows.

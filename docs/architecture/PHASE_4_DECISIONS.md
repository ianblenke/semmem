# Phase 4: Architectural Decisions (ADRs)

**Status**: Design Phase
**Date**: 2025-11-10
**Issue**: Part of SemMem MVP Phase 4

## Overview

Phase 4 adds support for tracking **Architectural Decision Records (ADRs)** in the semantic graph, completing the workflow from specification through implementation to documented decisions.

## Motivation

### The Problem

Software projects accumulate architectural decisions over time:
- Why did we choose GraphQL over REST?
- What database schema decisions were made?
- Which alternatives were considered and rejected?
- How do decisions relate to specs and implementation?

**Current Gap**: ADRs exist as isolated markdown files with no semantic connections to specs, issues, PRs, or code.

### The Solution

SemMem Phase 4 treats ADRs as **first-class entities** in the semantic graph:
```
Spec → Discussion → Issue → PR → Decision
  ↑                              ↓
  └──────────── relates ─────────┘
```

**Example Query**:
```graphql
query TraceDecisionImpact {
  decision(id: "ADR-001-graphql") {
    title
    status
    date

    # What specs does this decision affect?
    affectsSpecs {
      title
      status
    }

    # What issues implemented this decision?
    implementedBy {
      number
      state
      fixedBy {
        number
        mergedAt
      }
    }

    # Was this decision superseded?
    supersededBy {
      title
      date
    }
  }
}
```

## Architecture

### Component: DecisionProcessor

`DecisionProcessor` follows the same pattern as `SpecProcessor`:

```
┌─────────────────────┐
│  FileWatcher        │  ← Watches docs/decisions/*.md
│  (input component)  │     Emits FileEvent on changes
└──────────┬──────────┘
           │
           ▼
┌─────────────────────┐
│ DecisionProcessor   │  ← Parses ADR markdown
│  (processor)        │     Extracts metadata & relationships
│                     │     Emits EntityState
└──────────┬──────────┘
           │
           ▼
┌─────────────────────┐
│  GraphProcessor     │  ← Stores decision entity
│  (storage)          │     Creates edges to specs/issues
└─────────────────────┘
```

### ADR Markdown Format

DecisionProcessor supports multiple ADR formats:

**Format 1: Michael Nygard Style** (most common)
```markdown
# ADR 001: Use GraphQL for Query Interface

**Status**: Accepted
**Date**: 2025-11-10
**Supersedes**: ADR 005
**Superseded by**: ADR 015

## Context

We need an efficient query interface for AI agents...

## Decision

We will use GraphQL as the primary query interface.

## Consequences

### Positive
- Token-efficient queries
- Standard protocol

### Negative
- Server complexity
- Query depth limits

## References

- Spec: [Authentication](../../specs/auth.md)
- Implements: #42
- Related: /discussions/10
```

**Format 2: Alexandrian Pattern** (more structured)
```markdown
---
id: ADR-001
title: GraphQL for Query Interface
status: accepted
date: 2025-11-10
decision_makers:
  - Alice (architect)
  - Bob (backend lead)
consulted:
  - Carol (frontend)
informed:
  - Dev Team
---

# Problem Statement
...

# Decision
...

# Rationale
...
```

**Format 3: YAML Frontmatter** (flexible)
```markdown
---
title: Use GraphQL for Query Interface
status: accepted
date: 2025-11-10
context: SemMem Query Layer
decision_makers: [Alice, Bob]
affects_specs: [auth, storage]
supersedes: ADR-005
---

## Decision
We choose GraphQL...
```

**DecisionProcessor Support**:
- ✅ All three formats supported
- ✅ YAML frontmatter takes precedence
- ✅ Falls back to bold-field parsing (`**Status**: Accepted`)
- ✅ Extracts title from H1 if no frontmatter
- ✅ Detects references via regex (same as SpecProcessor)

### Entity Model

```go
// Decision represents an architectural decision record
type Decision struct {
    ID              string                 `json:"id"`
    Title           string                 `json:"title"`
    Status          DecisionStatus         `json:"status"`
    Date            time.Time              `json:"date"`
    Context         string                 `json:"context,omitempty"`
    Problem         string                 `json:"problem,omitempty"`
    Decision        string                 `json:"decision"`
    Rationale       string                 `json:"rationale,omitempty"`
    Consequences    DecisionConsequences   `json:"consequences,omitempty"`
    DecisionMakers  []string               `json:"decision_makers,omitempty"`
    Consulted       []string               `json:"consulted,omitempty"`
    Informed        []string               `json:"informed,omitempty"`
    FilePath        string                 `json:"file_path"`
    LastModified    time.Time              `json:"last_modified"`
    Properties      map[string]interface{} `json:"properties,omitempty"`
}

type DecisionStatus string

const (
    DecisionProposed   DecisionStatus = "proposed"
    DecisionAccepted   DecisionStatus = "accepted"
    DecisionRejected   DecisionStatus = "rejected"
    DecisionSuperseded DecisionStatus = "superseded"
    DecisionDeprecated DecisionStatus = "deprecated"
)

type DecisionConsequences struct {
    Positive []string `json:"positive,omitempty"`
    Negative []string `json:"negative,omitempty"`
    Neutral  []string `json:"neutral,omitempty"`
}
```

### Relationship Types

DecisionProcessor creates these edges:

| Edge Type | From | To | Description |
|-----------|------|-----|-------------|
| `affects` | Decision | Spec | Decision impacts this spec |
| `implements` | Issue | Decision | Issue implements decision |
| `documents` | Decision | PR | Decision documents PR rationale |
| `supersedes` | Decision | Decision | New decision replaces old |
| `references` | Decision | Discussion | Decision references discussion |

**Example EntityState**:
```json
{
  "node": {
    "id": "org.semmem.docs.decisions.001-graphql",
    "type": "org.semmem.decision",
    "properties": {
      "title": "Use GraphQL for Query Interface",
      "status": "accepted",
      "date": "2025-11-10T00:00:00Z",
      "context": "SemMem Query Layer",
      "decision": "We will use GraphQL...",
      "file_path": "docs/decisions/001-graphql.md"
    }
  },
  "edges": [
    {
      "to_entity_id": "org.semmem.docs.specs.auth",
      "edge_type": "affects",
      "weight": 1.0
    },
    {
      "to_entity_id": "org.semmem.github.issues.42",
      "edge_type": "implementedBy",
      "weight": 1.0
    }
  ]
}
```

## Implementation Plan

### Phase 4.1: Core DecisionProcessor

**Tasks**:
1. Create `processor/decision/` package
2. Implement `DecisionParser` (markdown parsing)
3. Implement `DecisionProcessor` (NATS integration)
4. Add component registration
5. Unit tests for parser edge cases

**Parser Features**:
- Parse YAML frontmatter
- Extract bold-field metadata (`**Status**: ...`)
- Detect title from H1 heading
- Extract decision sections (Context, Decision, Consequences)
- Detect cross-references to specs
- Detect issue/PR references
- Detect supersedes/superseded-by relationships

### Phase 4.2: FileWatcher Integration

**Tasks**:
1. Configure FileWatcher to watch `docs/decisions/*.md`
2. Handle create/update/delete events
3. Integration tests with real file events
4. Test relationship creation to specs/issues

### Phase 4.3: GraphQL Schema Extension

**Tasks**:
1. Add `Decision` type to GraphQL schema
2. Add `decision(id: ID!)` query
3. Add `decisions(status: String)` list query
4. Add `searchDecisions(query: String!)` semantic search
5. Add relationship resolvers (affects, implementedBy, supersedes)

**GraphQL Schema**:
```graphql
type Decision {
  id: ID!
  title: String!
  status: DecisionStatus!
  date: DateTime!
  context: String
  decision: String!
  rationale: String
  consequences: Consequences
  decisionMakers: [String!]!
  consulted: [String!]!
  informed: [String!]!

  # Relationships
  affectsSpecs: [Spec!]!
  implementedBy: [Issue!]!
  supersedes: Decision
  supersededBy: Decision
  references: [Discussion!]!
}

enum DecisionStatus {
  PROPOSED
  ACCEPTED
  REJECTED
  SUPERSEDED
  DEPRECATED
}

type Consequences {
  positive: [String!]!
  negative: [String!]!
  neutral: [String!]!
}

extend type Query {
  decision(id: ID!): Decision
  decisions(
    status: DecisionStatus
    limit: Int = 50
  ): [Decision!]!
  searchDecisions(
    query: String!
    limit: Int = 10
  ): [Decision!]!
}
```

### Phase 4.4: MCP Tool Integration

**Tasks**:
1. Add `semmem_get_decision` tool
2. Add `semmem_search_decisions` tool
3. Add `semmem_trace_decision_impact` tool
4. Update MCP server tests

**MCP Tools**:

```typescript
// Tool: semmem_get_decision
{
  name: "semmem_get_decision",
  description: "Get architectural decision record by ID",
  inputSchema: {
    type: "object",
    properties: {
      id: {
        type: "string",
        description: "Decision ID (e.g., 'ADR-001' or full IRI)"
      },
      include_affected_specs: {
        type: "boolean",
        default: false
      },
      include_implementations: {
        type: "boolean",
        default: false
      },
      include_supersedes_chain: {
        type: "boolean",
        default: false
      }
    },
    required: ["id"]
  }
}

// Tool: semmem_trace_decision_impact
{
  name: "semmem_trace_decision_impact",
  description: "Trace full impact of a decision across specs, issues, and PRs",
  inputSchema: {
    type: "object",
    properties: {
      decision_id: { type: "string" },
      max_depth: { type: "integer", default: 3 }
    },
    required: ["decision_id"]
  }
}
```

## Configuration

### FileWatcher Config

```json
{
  "component_type": "filewatcher",
  "config": {
    "watch_paths": [
      "docs/decisions"
    ],
    "patterns": ["*.md"],
    "ignore_patterns": ["README.md", "**/archive/**"],
    "output_subject": "semmem.file_events.decisions"
  }
}
```

### DecisionProcessor Config

```json
{
  "component_type": "decision_processor",
  "config": {
    "input_subject": "semmem.file_events.decisions",
    "output_subject": "semmem.entities.decisions",
    "decision_prefix": "org.semmem.docs.decisions",
    "parse_consequences": true,
    "detect_supersedes": true
  }
}
```

## Testing Strategy

### Unit Tests

```go
// processor/decision/parser_test.go
func TestParseDecision_YAMLFrontmatter(t *testing.T)
func TestParseDecision_BoldFields(t *testing.T)
func TestParseDecision_MixedFormats(t *testing.T)
func TestExtractConsequences(t *testing.T)
func TestDetectSupersedes(t *testing.T)
func TestDetectSpecReferences(t *testing.T)
```

### Integration Tests

```go
// test/integration/decision_workflow_test.go
func TestDecisionSync_WithSpecReferences(t *testing.T) {
    // 1. Create ADR file referencing spec
    // 2. Verify decision entity created
    // 3. Verify edge to spec created
}

func TestDecisionSupersedes(t *testing.T) {
    // 1. Create ADR-001
    // 2. Create ADR-002 that supersedes ADR-001
    // 3. Verify bidirectional edges
    // 4. Verify ADR-001 status updated
}

func TestDecisionToIssueLink(t *testing.T) {
    // 1. Create ADR mentioning issue #42
    // 2. Create GitHub issue #42 mentioning ADR
    // 3. Verify bidirectional relationship
}
```

### E2E Tests

```go
// test/e2e/decision_query_test.go
func TestGraphQLDecisionQuery(t *testing.T) {
    // Query decision with all relationships
    // Verify GraphQL response structure
}

func TestMCPGetDecision(t *testing.T) {
    // Call semmem_get_decision via MCP
    // Verify tool response
}
```

## Migration Path

### For Existing Projects

**Step 1**: Create `docs/decisions/` directory
```bash
mkdir -p docs/decisions
```

**Step 2**: Initialize with README
```markdown
# Architectural Decision Records

This directory contains ADRs documenting significant architectural decisions.

## Format

We follow the Michael Nygard ADR format:
- Title: Short, descriptive
- Status: proposed | accepted | rejected | superseded
- Context: Why are we making this decision?
- Decision: What are we deciding?
- Consequences: What are the trade-offs?
```

**Step 3**: Create first ADR (template)
```bash
cp docs/decisions/000-template.md docs/decisions/001-my-decision.md
```

**Step 4**: Configure SemMem
```json
{
  "components": [
    {
      "type": "filewatcher",
      "config": {
        "watch_paths": ["docs/decisions"],
        "output_subject": "semmem.file_events.decisions"
      }
    },
    {
      "type": "decision_processor",
      "config": {
        "input_subject": "semmem.file_events.decisions"
      }
    }
  ]
}
```

**Step 5**: Start SemMem - ADRs auto-sync to graph

## Success Criteria

Phase 4 is complete when:

- ✅ DecisionProcessor parses all three ADR formats
- ✅ Decisions appear as entities in semantic graph
- ✅ Cross-references to specs/issues/PRs work
- ✅ Supersedes relationships tracked bidirectionally
- ✅ GraphQL queries return decision data with relationships
- ✅ MCP tools can fetch and search decisions
- ✅ Integration tests cover decision workflow
- ✅ Documentation complete with migration guide

## Future Enhancements

### Phase 4.5: Decision Templates

Generate ADRs from templates:
```bash
semmem decision create --title "Use Redis for Caching" \
  --template nygard \
  --affects specs/caching.md \
  --implements issues/42
```

### Phase 4.6: Decision Analytics

GraphQL analytics queries:
```graphql
query DecisionAnalytics {
  decisionStats {
    totalDecisions
    acceptedCount
    supersededCount
    avgTimeToAcceptance
    mostReferencedSpecs {
      spec { title }
      decisionCount
    }
  }
}
```

### Phase 4.7: Decision Notifications

Notify team when decisions change status:
- New decision proposed → Slack notification
- Decision accepted → Update GitHub issue labels
- Decision superseded → Archive old decision

## References

- [ADR Format by Michael Nygard](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions)
- [ADR GitHub Organization](https://adr.github.io/)
- [Alexandrian Pattern for ADRs](https://github.com/joelparkerhenderson/architecture-decision-record)
- Phase 1 Spec: [Spec Processor Architecture](PHASE_1_SPECS.md)
- Phase 2 Spec: [GitHub Integration](PHASE_2_GITHUB.md)
- ADR 001: [GraphQL for Token Efficiency](../decisions/001-graphql-for-token-efficiency.md)

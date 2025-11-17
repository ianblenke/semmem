# ADR 001: GraphQL for Token-Efficient AI Agent Queries

**Status**: Accepted
**Date**: 2025-11-10
**Context**: SemMem MVP - Phase 1 Query Interface

## Context and Problem Statement

AI agents (via MCP or direct API) need to query the SemMem semantic graph efficiently. The challenge is balancing:

1. **Token efficiency**: LLMs have context window limits and token costs
2. **Query flexibility**: Agents need to request exactly what they need
3. **Relationship traversal**: Following entity relationships is common
4. **Real-time updates**: Agents benefit from live data

The **under-fetching** problem: If we provide minimal APIs, agents must make multiple requests to gather related data, consuming tokens on each round-trip.

The **over-fetching** problem: If we provide rich objects with all relationships, agents waste tokens receiving data they don't need.

## Decision Drivers

- **Token Cost**: Every token sent to/from an LLM has a cost (monetary and context window)
- **Under/Over Fetch**: This is a **solved problem** in the GraphQL ecosystem
- **Competing Approaches**: Some suggest agentic code generation to build custom queries, but this adds complexity and latency
- **Simplicity**: GraphQL provides a standard, well-understood solution

## Considered Options

### Option 1: REST API with Fixed Endpoints ❌

```
GET /specs/{id}
GET /specs/{id}/dependencies
GET /specs/{id}/implementations
```

**Problems**:
- Under-fetching: Need 3+ requests to get spec with relationships
- Over-fetching: Can't request partial data
- Token waste: Multiple round-trips, redundant context

### Option 2: Agentic Code Generation 🤔

Allow agents to write custom queries/code to fetch exactly what they need.

**Problems**:
- Complexity: Agent must understand query DSL or generate code
- Latency: Extra round-trip for code generation
- Error-prone: Generated code may have bugs
- Token waste: Describing how to query costs tokens

### Option 3: GraphQL (Chosen) ✅

```graphql
query GetSpec {
  spec(id: "org.semmem.docs.specs.auth") {
    title
    status
    dependencies {
      id
      title
    }
    implementedBy {
      number
      state
    }
  }
}
```

**Advantages**:
- **Precise fetching**: Agents request exactly what they need
- **Single request**: All related data in one query
- **Standard protocol**: Well-documented, tooling exists
- **Introspection**: Agents can discover schema
- **Real-time**: Subscriptions for live updates

## Decision

**We choose GraphQL** as the primary query interface for SemMem.

## Rationale

### Token Efficiency

GraphQL solves under/over fetching elegantly:

**Example: Comparing token usage**

REST (under-fetching):
```
Request 1: GET /specs/auth → 500 tokens
Request 2: GET /specs/auth/dependencies → 400 tokens
Request 3: GET /specs/auth/implementations → 600 tokens
Total: 1500 tokens + 3 round-trips
```

GraphQL:
```graphql
query {
  spec(id: "auth") {
    title
    dependencies { id }
    implementedBy { number }
  }
}
→ 600 tokens, 1 round-trip
```

**Savings: 60% fewer tokens, 67% fewer round-trips**

### Relationship Traversal

SemMem is fundamentally about **relationships**:
- Specs → Issues → PRs → Code
- Discussions → Issues → Specs
- Decisions → Specs → Code

GraphQL naturally models these relationships:

```graphql
query TraceWorkflow {
  spec(id: "auth") {
    discussedIn {
      title
      answered
    }
    implementedBy {
      number
      fixes {
        number
        state
      }
    }
  }
}
```

### Standard Protocol

GraphQL is a **solved problem**:
- Mature specification
- Excellent tooling (GraphiQL, Apollo, etc.)
- Client libraries in every language
- AI models understand GraphQL syntax
- No need to invent custom DSL

## Consequences

### Positive

- ✅ **Token-efficient**: Agents fetch exactly what they need
- ✅ **Single request**: All data in one query
- ✅ **Discoverable**: Schema introspection
- ✅ **Real-time**: GraphQL subscriptions
- ✅ **Standard**: Well-understood protocol
- ✅ **Flexible**: Agents can request any combination

### Negative

- ❌ **Server complexity**: Must implement resolvers
- ❌ **Query depth**: Need to limit traversal depth
- ❌ **N+1 queries**: Need dataloader pattern
- ⚠️ **MCP integration**: Need to expose GraphQL via MCP tools

### Neutral

- MCP server will **wrap GraphQL** for Claude Desktop integration
- Agents can use either GraphQL directly or MCP tools
- Both interfaces query the same underlying semantic graph

## Implementation Notes

### Phase 1: Basic Schema

```graphql
type Spec {
  id: ID!
  title: String!
  status: String!
  dependencies: [Spec!]!
}

type Doc {
  id: ID!
  title: String!
  references: [Spec!]!
}

type Query {
  spec(id: ID!): Spec
  specs(status: String): [Spec!]!
  searchSpecs(query: String!): [Spec!]!
}

type Subscription {
  specUpdated: Spec!
}
```

### Phase 2: GitHub Entities

Extend schema with Issue, Discussion, PR types and relationships.

### MCP Integration

MCP tools will issue GraphQL queries internally:

```typescript
// MCP Tool: semmem_get_spec
async function getSpec(params: { name: string }) {
  const query = `
    query GetSpec($id: ID!) {
      spec(id: $id) {
        title
        dependencies { id title }
      }
    }
  `;
  return graphql(query, { id: params.name });
}
```

## Alternatives Considered

### REST + Hypermedia (HATEOAS)

Could reduce under-fetching with embedded links, but:
- Still requires multiple requests
- Complex to implement correctly
- Not standard in practice

### gRPC/Protobuf

Binary efficiency but:
- Not human-readable
- Harder for AI agents to use
- Still requires predefined message shapes

### Custom Query DSL

Could invent our own, but:
- Reinventing solved problem
- More documentation burden
- Worse tooling ecosystem

## References

- [GraphQL Specification](https://spec.graphql.org/)
- [Under-fetching and Over-fetching](https://www.apollographql.com/blog/graphql-explained-5844742f195e)
- [Model Context Protocol](https://modelcontextprotocol.io/)
- [Token Efficiency in LLM Applications](https://www.anthropic.com/research/building-effective-agents)

## Related Decisions

- **ADR 002** (future): MCP tool design wrapping GraphQL
- **ADR 003** (future): Rate limiting and query complexity limits

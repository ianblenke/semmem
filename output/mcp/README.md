# SemMem MCP Server

Model Context Protocol server for AI agent integration with SemMem.

## Status: Scaffold Implementation

This is a **scaffold implementation** that provides the component structure and integration points but requires full MCP protocol implementation.

## What's Implemented

- ✅ Component lifecycle (Initialize/Start/Stop)
- ✅ Configuration management
- ✅ Component registration
- ✅ Integration with SemStreams component system
- ✅ NATS client integration for querying entities

## What's Needed

### 1. MCP Protocol Implementation

- JSON-RPC 2.0 over stdio
- Message framing and parsing
- Error handling per MCP spec
- Tool registration and discovery
- Schema introspection

### 2. Tool Handlers

Implement the following MCP tools:

**semmem_get_entity**
```typescript
Input: { entity_id: string }
Output: Entity (full state + relationships)
```

**semmem_search**
```typescript
Input: {
  query: string
  types?: string[]  // ["spec", "doc"]
  limit?: number
}
Output: Entity[]
```

**semmem_find_related**
```typescript
Input: {
  entity_id: string
  predicate?: string
  depth?: number
}
Output: Entity[]
```

**semmem_get_spec**
```typescript
Input: { name: string }
Output: Spec
```

**semmem_schema**
```typescript
Input: { entity_type?: string }
Output: Schema definition
```

### 3. Entity Querying

- Query GraphProcessor via NATS request/reply for entity state
- Query IndexEngine for semantic search
- Implement relationship traversal
- Cache results with TTL

### 4. Cache Management

- Subscribe to `entity.>` for cache invalidation
- TTL-based expiration
- Memory-efficient storage

## Integration

### NATS Subjects

Query subjects to implement:
- `graph.query.entity.{entity_id}` - Get entity by ID
- `graph.query.search` - Search entities
- `graph.query.related.{entity_id}` - Find related entities

### Configuration

```json
{
  "mcp_server": {
    "type": "output",
    "name": "mcp",
    "enabled": false,
    "config": {
      "transport": "stdio",
      "cache_ttl": "5m",
      "enable_semantic_search": true,
      "enable_graph_queries": true,
      "max_search_results": 50,
      "max_relationship_depth": 3
    }
  }
}
```

### Claude Desktop Integration

Once implemented, add to Claude Desktop config:

```json
{
  "mcpServers": {
    "semmem": {
      "command": "/path/to/semmem",
      "args": ["--mcp", "--config", "semmem-dev.json"]
    }
  }
}
```

## References

- [Model Context Protocol Spec](https://modelcontextprotocol.io/docs/spec)
- [MCP SDK for Go](https://github.com/mark3labs/mcp-go)
- [JSON-RPC 2.0 Spec](https://www.jsonrpc.org/specification)

## Implementation Priority

This component is marked as **lower priority** for Phase 1 since:
1. GraphQL server provides query capabilities
2. Full MCP protocol implementation is substantial
3. Can be implemented in Phase 2 or 3 once query patterns are established

For now, focus on GraphQL server for query capabilities.

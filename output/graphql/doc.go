// Package graphql provides a GraphQL server for querying the SemMem
// semantic graph.
//
// The GraphQL server subscribes to entity events for real-time updates
// and queries SemStreams' GraphProcessor and IndexEngine for data.
//
// # Schema
//
// Types: Spec, Doc, Issue, Discussion, PullRequest, CodeContext, Decision
//
// Queries:
//   - Get individual entities by ID
//   - List entities with filters (status, category, etc.)
//   - Search entities across all types
//   - Relationship queries (related entities, impact analysis)
//
// Subscriptions:
//   - Real-time entity updates
//   - Discussion answers
//   - PR merges
//
// # Configuration
//
//	{
//	  "component_type": "output",
//	  "name": "graphql_server",
//	  "enabled": true,
//	  "config": {
//	    "port": 8080,
//	    "path": "/graphql",
//	    "playground": true,
//	    "subscriptions": true
//	  }
//	}
//
// # Access
//
//   - GraphQL endpoint: http://localhost:8080/graphql
//   - GraphQL Playground: http://localhost:8080/graphql (when enabled)
package graphql

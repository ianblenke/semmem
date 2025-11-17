// Package semmem provides a self-referencing development memory system
// built on SemStreams' event-driven component architecture.
//
// SemMem (Semantic Memory) transforms SemStreams from a generic framework
// into a self-aware, context-rich development platform by creating a living
// knowledge graph of specifications, issues, code context, decisions, and
// community conversations.
//
// # Architecture
//
// SemMem follows SemStreams' component pattern with NATS messaging:
//
//   - Input Components: Monitor external sources (filesystem, GitHub API)
//   - Processor Components: Parse and extract semantic entities
//   - Storage Components: GraphProcessor, IndexEngine, ObjectStore (from SemStreams)
//   - Output Components: GraphQL API, MCP server, WebUI
//
// # Core Innovation
//
// The "self-licking ice cream cone" effect: SemMem uses SemStreams to track
// SemStreams' own development, creating a comprehensive view of:
//   - What we're building (specs)
//   - What we're working on (issues)
//   - How we're building it (code)
//   - Why we made decisions (discussions, ADRs)
//
// # Entity Types
//
// SemMem tracks multiple entity types in the semantic graph:
//   - Specs: Specification documents with dependencies
//   - Docs: Documentation files with references
//   - Issues: GitHub issues with labels and assignees
//   - Discussions: GitHub discussions with Q&A and comments
//   - PullRequests: PRs with reviews and file changes
//   - Code: Code elements (packages, structs, functions)
//   - Decisions: Architectural Decision Records (ADRs)
//
// # Key Differentiators from Beads
//
//   - Semantic relationships between all entities
//   - Real-time context through live entity states
//   - Multi-source integration (specs, GitHub, code)
//   - Graph-based queries for dependencies and impact
//   - MCP server integration for LLM agents
//   - Standards-compliant through SemStreams' OGC/RDF translation
//
// # Usage
//
// Start SemMem with a configuration file:
//
//	semmem --config configs/semmem-dev.json
//
// For MCP integration with Claude Desktop:
//
//	semmem --mcp --config configs/semmem-dev.json
package semmem

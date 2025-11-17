// Package mcp provides a Model Context Protocol (MCP) server for
// AI agent integration with SemMem.
//
// The MCP server exposes SemMem's semantic graph to LLM agents via
// stdio transport, enabling agents to query entities, search across
// types, and traverse relationships.
//
// # MCP Tools
//
// Basic Entity Operations:
//   - semmem_get_entity: Get entity by ID
//   - semmem_search: Search across all entity types
//   - semmem_find_related: Find related entities
//
// Spec Operations:
//   - semmem_get_spec: Get spec by name
//
// GitHub Operations:
//   - semmem_get_issue: Get issue by number
//   - semmem_search_issues: Search issues
//   - semmem_get_discussion: Get discussion with comments
//   - semmem_search_discussions: Search discussions
//   - semmem_get_pr: Get pull request with reviews
//   - semmem_search_prs: Search pull requests
//
// Code Operations (Phase 3 - deferred post-MVP):
//   - semmem_get_code: Get code element
//   - semmem_search_code: Search code
//   - semmem_find_code_implementation: Find code implementing spec
//
// Decision Operations:
//   - semmem_get_decision: Get decision by ID with relationships
//   - semmem_search_decisions: Search decisions by query or filter by status
//   - semmem_find_impacting_decisions: Find decisions impacting an entity
//   - semmem_explain_decision: Explain architectural choice by topic
//   - semmem_decision_evolution: Get full supersedes chain for a decision
//
// Workflow Operations:
//   - semmem_trace_workflow: Trace complete workflow (spec → discussion → issue → PR → code)
//   - semmem_find_implementation: Find spec implementation (PRs + code)
//
// # Claude Desktop Integration
//
// Add to claude_desktop_config.json:
//
//	{
//	  "mcpServers": {
//	    "semmem": {
//	      "command": "/path/to/semmem",
//	      "args": ["--mcp", "--config", "semmem-dev.json"]
//	    }
//	  }
//	}
package mcp

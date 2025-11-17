// Package spec provides a SemStreams processor component that parses
// specification markdown files and extracts semantic entities.
//
// The Processor subscribes to file change events, parses markdown
// frontmatter and content, detects cross-references, and emits entity
// and relationship events.
//
// # Input Events
//
// Subscribes to: specs.file.changed
//
// # Processing
//
//   - Parse YAML frontmatter (title, status, version, dependencies)
//   - Extract section headers and content
//   - Detect cross-references: [Link](../other-spec.md)
//   - Detect issue references: #42, GH-42
//   - Detect discussion references: /discussions/15
//   - Store full content in ObjectStore
//
// # Output Events
//
// Emits:
//   - entity.specs.{spec-name}: Spec entity
//   - graph.events: Relationship mutations (spec.depends_on, etc.)
//
// # Entity Schema
//
//	{
//	  "entity_id": "org.semmem.docs.specs.auth-system",
//	  "title": "Authentication System Specification",
//	  "status": "active",
//	  "version": "2.1.0",
//	  "category": "security",
//	  "dependencies": ["user-management", "token-service"]
//	}
package spec

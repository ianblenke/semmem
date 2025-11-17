// Package docs provides a SemStreams processor component that parses
// documentation files and extracts entities.
//
// The DocsProcessor handles general documentation files (simpler than
// spec files), extracting titles and references to other entities.
//
// # Input Events
//
// Subscribes to: docs.file.changed
//
// # Processing
//
//   - Parse optional YAML frontmatter
//   - Extract title from frontmatter or first # header
//   - Detect spec references: specs/auth.md
//   - Detect issue references: #42
//   - Store content in ObjectStore
//
// # Output Events
//
// Emits:
//   - entity.docs.{doc-path}: Doc entity
//   - graph.events: Relationship mutations (doc.references, etc.)
package docs

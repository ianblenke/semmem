// Package discussion provides a SemStreams processor component that
// extracts discussion entities, comments, and relationships.
//
// The Processor parses GitHub Discussions (with comments),
// detects entity mentions, tracks answer relationships, and emits
// all entities to the graph.
//
// # Input Events
//
// Subscribes to: discussions.github.updated
//
// # Processing
//
//   - Extract discussion metadata
//   - Extract comment entities
//   - Mark answer relationships
//   - Detect entity mentions (specs, issues, code)
//   - Store content in ObjectStore
//
// # Reference Detection
//
//   - Spec refs: "docs/specs/auth.md", "authentication specification"
//   - Issue refs: "#42", "GH-42", full URLs
//   - Code refs: "pkg/processor/graph", function names
//   - Discussion refs: Links to other discussions
//
// # Output Events
//
// Emits:
//   - entity.discussions.{number}: Discussion entity
//   - entity.discussions.{number}.comments.{id}: Comment entities
//   - graph.events: Relationship mutations (discussion.about, discussion.answered_by, etc.)
package discussion

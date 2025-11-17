// Package issue provides a SemStreams processor component that extracts
// issue entities and relationships from GitHub Issues.
//
// The Processor parses GitHub issue JSON, detects references to
// specs/discussions/other issues, and creates the semantic graph.
//
// # Input Events
//
// Subscribes to: issues.github.updated
//
// # Reference Detection
//
//   - Spec refs: "Implements docs/specs/auth.md"
//   - Issue refs: "Blocks #42", "Depends on #15"
//   - Discussion refs: "See discussion #23"
//
// # Output Events
//
// Emits:
//   - entity.issues.{number}: Issue entity
//   - graph.events: Relationship mutations
package issue

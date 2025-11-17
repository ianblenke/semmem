// Package decision provides a processor for Architectural Decision Records (ADRs).
//
// The DecisionProcessor monitors ADR files (markdown documents describing technical
// decisions) and creates decision entities in the semantic graph. It extracts metadata
// from frontmatter and detects relationships to specs, issues, and other decisions.
//
// # Architecture
//
// The processor follows the standard SemMem entity-processor-graph pattern:
//
//	FileWatcher → DecisionProcessor → GraphProcessor
//	  (events)      (parse ADRs)       (store graph)
//
// # Entity Structure
//
// DecisionEntity represents an architectural decision with:
//   - Title, number, status (proposed, accepted, deprecated, superseded)
//   - Context, decision text, consequences
//   - Relationships: supersedes other decisions, references specs/issues
//
// # Example ADR Format
//
// ADRs use markdown with optional YAML frontmatter:
//
//	---
//	number: 001
//	title: Use NATS for messaging
//	status: accepted
//	date: 2025-01-15
//	---
//
//	# Context
//	We need a messaging system for component communication...
//
//	# Decision
//	We will use NATS JetStream...
//
//	# Consequences
//	- Positive: Event-driven architecture
//	- Negative: Operational complexity
//
// # Reference Detection
//
// The processor automatically detects:
//   - Spec references: "Implements spec: auth.md"
//   - Issue references: "#42", "Fixes #123"
//   - Decision supersession: "Supersedes ADR-003"
//
// # Phase
//
// Phase 4: Decision Tracking
//   - ADR parsing and entity creation
//   - Decision impact analysis
//   - Architectural choice traceability
package decision

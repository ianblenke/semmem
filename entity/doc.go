// Package entity defines the core entity types for SemMem's semantic graph.
//
// SemMem tracks multiple entity types representing different aspects of
// software development:
//
//   - SpecEntity: Specification documents with status, version, dependencies
//   - DocEntity: Documentation files with references
//   - IssueEntity: GitHub issues with labels, assignees, state
//   - DiscussionEntity: GitHub discussions with Q&A, comments, answers
//   - DiscussionCommentEntity: Comments within discussions
//   - PullRequestEntity: PRs with review state, approvals, file changes
//   - PRReviewEntity: Code reviews with approval state
//   - CodeEntity: Code elements (packages, structs, interfaces, functions)
//   - DecisionEntity: Architectural Decision Records (ADRs)
//
// All entities follow a hierarchical EntityID structure:
//
//	org.semmem.{domain}.{system}.{type}.{instance}
//
// For example:
//   - org.semmem.docs.specs.auth-system
//   - org.semmem.github.issues.42
//   - org.semmem.github.discussions.15
//   - org.semmem.code.semstreams.processor.graph.GraphProcessor
//   - org.semmem.decisions.messaging-system
//
// Entities are stored in SemStreams' GraphProcessor with their properties,
// and relationships between entities are tracked using semantic predicates
// defined in the vocabulary package.
package entity

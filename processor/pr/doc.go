// Package pr provides a SemStreams processor component that extracts
// PR entities, reviews, and implementation relationships.
//
// The Processor parses GitHub Pull Requests (with reviews and file changes),
// detects spec implementations and issue fixes, and creates the complete
// workflow graph.
//
// # Input Events
//
// Subscribes to:
//   - prs.github.updated
//   - prs.github.merged
//   - prs.github.reviewed
//
// # Reference Detection
//
//   - Spec refs: "Implements docs/specs/auth.md"
//   - Issue fixes: "Fixes #42", "Closes #15", "Resolves #23"
//   - Discussion refs: "See discussion #10"
//   - Closing issues from GitHub API
//
// # Relationship Creation
//
//   - pr.implements → spec
//   - pr.fixes → issue
//   - pr.discussed_in → discussion
//   - pr.reviewed_by → users
//   - pr.approved_by → users (filtered for APPROVED state)
//   - pr.merged_by → user
//
// # Output Events
//
// Emits:
//   - entity.prs.{number}: PullRequest entity
//   - entity.prs.{number}.reviews.{id}: PRReview entities
//   - graph.events: Relationship mutations
package pr

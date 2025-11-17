// Package vocabulary defines the SemMem ontology and semantic predicates
// used to express relationships between entities.
//
// # Predicate Categories
//
// Specification Relationships:
//   - spec.depends_on: One spec requires another
//   - spec.implements: Spec implements a requirement
//   - spec.supersedes: Newer version replaces older
//   - spec.discussed_in: Links to GitHub Discussion
//
// Issue Relationships:
//   - issue.blocks: Blocks another issue
//   - issue.blocked_by: Blocked by another issue
//   - issue.implements: Implements a spec
//   - issue.relates_to: Related to code/specs
//   - issue.discussed_in: Extended discussion thread
//
// Discussion Relationships:
//   - discussion.about: Primary topic (spec/issue/code)
//   - discussion.answered_by: Accepted answer comment
//   - discussion.related_to: Related discussions
//   - discussion.mentions: Referenced entities
//   - discussion.extends: Continues topic from issue
//
// Pull Request Relationships:
//   - pr.implements: PR implements a spec
//   - pr.fixes: PR fixes an issue
//   - pr.references: PR references other entities
//   - pr.changes: PR modifies code/docs
//   - pr.reviewed_by: User reviewed the PR
//   - pr.approved_by: User approved the PR
//   - pr.merged_by: User merged the PR
//   - pr.discussed_in: PR discussed elsewhere
//
// Code Relationships:
//   - code.implements: Code implements spec/interface
//   - code.uses: Code uses another code element
//   - code.tested_by: Test coverage
//   - code.changed_by: Modified by PR
//   - code.discussed_in: Design discussions
//
// Decision Relationships:
//   - decision.impacts: Decision affects specs/code
//   - decision.supersedes: Replaces old decision
//   - decision.discussed_in: Discussion thread
//   - decision.implemented_by: PRs implementing decision
//
// All predicates use dotted notation for semantic clarity and efficient
// NATS subject matching.
package vocabulary

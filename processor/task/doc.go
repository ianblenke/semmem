// Package task implements the TaskProcessor component for SemMem.
//
// The TaskProcessor automates the workflow of converting spec-kit task
// checklists into GitHub issues, providing a bridge between specification
// and execution.
//
// # Architecture
//
// TaskProcessor subscribes to file events for task checklist files
// (typically in `.specify/specs/{spec-id}/checklists/*.md`) and:
//
//  1. Parses checkbox-style tasks from markdown
//  2. Extracts task metadata (priority, assignee, labels, dependencies)
//  3. Computes task hash for idempotency
//  4. Creates GitHub issues via API
//  5. Stores task → issue mapping in NATS KV
//  6. Links issues back to originating spec
//
// # Source of Truth Strategy
//
// To avoid split-brain scenarios:
//   - Spec-kit is the source of truth for task **definition**
//   - GitHub is the execution layer for task **implementation**
//   - Sync is one-way: spec-kit → GitHub
//   - Task text edits should happen in spec-kit, not GitHub
//
// # Task File Format
//
// TaskProcessor supports standard markdown checkbox format:
//
//	## Implementation Tasks
//
//	- [ ] Create JWT token generation service
//	- [ ] Implement token signing
//	- [x] Completed task (skipped)
//
// With optional metadata:
//
//	- [ ] **P1** Set up Redis cluster
//	  - Assignee: @ops-team
//	  - Labels: backend, infrastructure
//	  - Estimate: 2 days
//	  - Depends on: #123
//
// # Idempotency
//
// Tasks are identified by SHA-256 hash of normalized text. The processor
// maintains a mapping store (NATS KV) to track which tasks already have
// GitHub issues, preventing duplicate issue creation.
//
// # Configuration Example
//
//	{
//	  "type": "task_processor",
//	  "config": {
//	    "input_subject": "semmem.file_events.tasks",
//	    "github_token_env": "GITHUB_TOKEN",
//	    "github_repo": "c360/semmem",
//	    "auto_create_issues": true,
//	    "issue_labels": ["spec-kit", "automated"],
//	    "mapping_kv_bucket": "semmem_task_mappings"
//	  }
//	}
//
// # GitHub Issue Template
//
// Created issues include:
//   - Task description as issue title
//   - Link back to spec and checklist file
//   - Labels from task metadata
//   - Priority mapping (P1/P2/P3 → priority labels)
//   - Assignee from task metadata
//   - Dependencies in issue body
//
// # Future Enhancements
//
// Phase 2 may include bidirectional sync:
//   - Update task checkboxes when issues are closed
//   - Sync comments/updates back to spec-kit
//
// However, the current design prioritizes simplicity and avoids split-brain
// by keeping spec-kit as the authoritative source for task structure.
package task

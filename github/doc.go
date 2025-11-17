// Package github provides unified GitHub API client for SemMem.
//
// This package centralizes all GitHub API interactions, supporting both:
//   - READ operations: Syncing issues, PRs, discussions into SemMem
//   - WRITE operations: Creating issues from spec-kit tasks
//
// # Architecture
//
// The Client interface provides a single abstraction for all GitHub operations,
// ensuring:
//
//	• Shared rate limiting (5000 req/hr across all operations)
//	• Single authentication token management
//	• Consistent error handling and retry logic
//	• Mock-able interface for testing
//
// # Rate Limiting
//
// GitHub enforces a rate limit of 5000 requests per hour for authenticated
// requests. This limit is shared across ALL operations - reads and writes
// both count against the same limit.
//
// The centralized client tracks rate limit usage and coordinates between:
//   - input/github (syncing data IN)
//   - processor/task (creating issues OUT)
//
// # Usage: READ Operations (Existing)
//
//	client, err := github.NewClient(token, owner, repo)
//	if err != nil {
//	    return err
//	}
//
//	// List recent issues
//	issues, err := client.ListIssues(ctx, github.ListOptions{
//	    State: "all",
//	    Since: "2025-01-01T00:00:00Z",
//	})
//
// # Usage: WRITE Operations (New)
//
//	// Create issue from spec-kit task
//	issue, err := client.CreateIssue(ctx, github.CreateIssueRequest{
//	    Title: "Implement JWT token generation",
//	    Body: "Task from spec 001-jwt-auth\n\n[Link to spec](../specs/001-jwt-auth/spec.md)",
//	    Labels: []string{"spec-kit", "automated", "backend"},
//	    Assignees: []string{"backend-team"},
//	})
//
// # READ vs WRITE Coordination
//
// When TaskProcessor creates an issue, input/github will attempt to sync it
// back! To prevent duplication:
//
//  1. TaskProcessor creates issues with label "spec-kit-automated"
//  2. Stores task→issue mapping in NATS KV
//  3. input/github checks for automated label during sync
//  4. Creates proper entity relationship: spec → task → issue
//
// # Testing
//
// The package provides a MockClient for unit tests:
//
//	mock := github.NewMockClient()
//	mock.OnCreateIssue(func(req CreateIssueRequest) (*Issue, error) {
//	    return &Issue{Number: 123, Title: req.Title}, nil
//	})
//
//	// Use mock in tests
//	processor := task.NewProcessor(mock, ...)
//
// # Error Handling
//
// The client wraps all errors with context:
//
//	• Rate limit exceeded → wait and retry
//	• 4xx errors → invalid request (permanent)
//	• 5xx errors → temporary failure (retry with backoff)
//	• Network errors → retry with exponential backoff
//
// # Future Enhancements
//
// The centralized design makes it easy to add:
//   - Comment creation (decisions → issue comments)
//   - PR creation (automated from specs)
//   - Webhook handling (real-time updates)
//   - Label/milestone management
package github

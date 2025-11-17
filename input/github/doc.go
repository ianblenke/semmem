// Package github provides SemStreams input components for syncing data
// from GitHub (Issues, Discussions, Pull Requests).
//
// # Components
//
//   - GitHubIssueSync: Polls GitHub Issues REST API
//   - GitHubDiscussionSync: Polls GitHub Discussions GraphQL API
//   - GitHubPRSync: Polls GitHub Pull Requests GraphQL API
//
// All components track sync state in NATS KV buckets to enable incremental
// updates and handle pagination correctly.
//
// # Authentication
//
// Requires GITHUB_TOKEN environment variable with appropriate scopes:
//   - repo: Full repository access (for private repos)
//   - public_repo: Public repository access (for public repos)
//
// # Rate Limiting
//
// GitHub API has rate limits:
//   - REST API: 5,000 requests/hour (authenticated)
//   - GraphQL API: 5,000 points/hour
//
// Components respect rate limits and include backoff/retry logic.
//
// # Event Schemas
//
// Each component emits events for downstream processors:
//   - issues.github.updated: Issue data
//   - discussions.github.updated: Discussion + comments
//   - prs.github.updated/merged/reviewed: PR data with reviews
package github

// Package github provides test fixtures and utilities for GitHub-related tests.
//
// This package contains realistic GitHub API response fixtures and helper functions
// for testing GitHub integration components (IssueSync, DiscussionSync, PRSync).
// All fixtures are based on actual GitHub REST and GraphQL API responses.
//
// # Fixtures
//
// JSON fixtures are stored in ../fixtures/github/ and include:
//   - Issues with labels, assignees, and references
//   - Discussions with Q&A, comments, and answers
//   - Pull Requests with reviews, approvals, and file changes
//
// # Loading Fixtures
//
// Use the provided helper functions to load fixtures:
//
//	issue := LoadIssueFixture(t, "issue_with_spec_refs.json")
//	discussion := LoadDiscussionFixture(t, "discussion_with_answer.json")
//	pr := LoadPRFixture(t, "pr_with_reviews.json")
//
// # Mock Servers
//
// The package provides mock HTTP servers for testing GitHub API integration:
//
//	MockRESTServer:    Simulates GitHub REST API v3
//	MockGraphQLServer: Simulates GitHub GraphQL API v4
//
// These servers return fixture data for specific endpoints, allowing integration
// tests to run without real GitHub API calls.
//
// # Fixture Types
//
// The package defines Go structs matching GitHub's API response format:
//   - Issue: GitHub REST API issue response
//   - Discussion: GitHub GraphQL discussion response
//   - PullRequest: GitHub REST API PR response with reviews
//   - PRReview: Code review on a pull request
//   - DiscussionComment: Comment on a discussion
//
// # Testing Philosophy
//
// SemMem uses real test fixtures instead of mocks for GitHub API responses.
// This ensures:
//   - Tests validate actual GitHub response formats
//   - Breaking changes in GitHub API are detected
//   - Realistic edge cases (missing fields, null values) are tested
//
// See ../integration/github_workflow_test.go for usage examples.
package github

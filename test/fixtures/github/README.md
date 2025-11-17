# GitHub API Test Fixtures

This directory contains sample GitHub API responses for testing GitHub sync components and processors.

## Fixtures

### Issues

**`issue_with_spec_refs.json`** - Sample GitHub issue with spec references
- Issue #42: "Implement authentication system"
- State: open
- References: `docs/specs/auth.md`, discussion #15
- Contains: labels, assignees, cross-references

Used for testing:
- IssueProcessor reference detection
- Spec relationship extraction
- Issue entity creation

### Discussions

**`discussion_with_answer.json`** - Sample GitHub discussion with Q&A
- Discussion #15: "How to implement authentication?"
- Category: Q&A
- Status: Answered
- Contains: 2 comments, 1 marked as answer
- References: specs, issues, PRs

Used for testing:
- DiscussionProcessor parsing
- Comment extraction
- Answer relationship detection
- Entity mention detection

### Pull Requests

**`pr_with_reviews.json`** - Sample GitHub PR with reviews
- PR #123: "Implement JWT authentication"
- State: merged
- Contains: 3 reviews (1 changes requested → 2 approved)
- References: implements #42, fixes #41, discussion #15
- Metrics: 342 additions, 28 deletions, 15 files

Used for testing:
- PRProcessor parsing
- Review extraction
- Approval counting
- Issue closing relationships
- Spec implementation detection

## Usage

### Load Fixture in Test

```go
import (
    "encoding/json"
    "os"
    "testing"
)

func loadFixture(t *testing.T, path string) []byte {
    t.Helper()
    data, err := os.ReadFile(path)
    if err != nil {
        t.Fatalf("failed to load fixture: %v", err)
    }
    return data
}

func TestSomething(t *testing.T) {
    issueJSON := loadFixture(t, "test/fixtures/github/issue_with_spec_refs.json")

    var issue GitHubIssue
    json.Unmarshal(issueJSON, &issue)

    // Test with fixture data
}
```

### Mock HTTP Server

```go
func setupMockGitHub(t *testing.T, fixturePath string) *httptest.Server {
    return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        data := loadFixture(t, fixturePath)
        w.Header().Set("Content-Type", "application/json")
        w.Write(data)
    }))
}
```

## Fixture Format

All fixtures follow actual GitHub API response formats:

- **Issues**: GitHub REST API `/repos/{owner}/{repo}/issues/{number}`
- **Discussions**: GitHub GraphQL API `discussion(number: Int!)`
- **Pull Requests**: GitHub REST API `/repos/{owner}/{repo}/pulls/{number}` with reviews

## Adding New Fixtures

When adding new fixtures:

1. Base them on actual GitHub API responses
2. Include realistic cross-references (specs, issues, discussions, PRs)
3. Document what patterns the fixture tests
4. Update this README with usage examples

## Cross-Reference Patterns

Fixtures include these reference patterns for testing:

- **Spec refs**: `docs/specs/auth.md`, `docs/specs/storage.md`
- **Issue refs**: `#42`, `Implements #42`, `Fixes #41`, `Blocks #43`
- **Discussion refs**: `discussion #15`, `/discussions/15`
- **PR refs**: `PR #123`, `pull/123`

These should match the regex patterns in processors:
- `docs/specs/[\w-]+\.md`
- `#\d+`
- `Implements #\d+`
- `Fixes #\d+`
- `discussion #\d+`

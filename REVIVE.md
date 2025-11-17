# Revive Linting for SemMem

## Running Revive

**Recommended (using Task):**

```bash
task lint        # Run revive with friendly output
task lint:ci     # Run revive for CI (exits on warnings)
task lint:all    # Run vet + fmt + revive
```

**Direct command (if Task not available):**

```bash
revive -exclude "output/graphql/schema.resolvers.go" -formatter friendly ./...
```

## CI Integration

For CI/CD pipelines, use:

```bash
task lint:ci
# Or directly:
revive -exclude "output/graphql/schema.resolvers.go" -formatter stylish -set_exit_status ./...
```

## Current Status

**Generated Code (Excluded):**
- `output/graphql/schema.resolvers.go` - 34 unused ctx parameters (gqlgen generated)

**Remaining Issues: 37** (all in real code)

All 37 issues are **stuttering type names** per Go naming conventions:

### Examples of Stuttering Names

```go
// ❌ WRONG (stutters)
package entity
type EntityType string

// ✅ CORRECT
package entity
type Type string  // Used as entity.Type by importers
```

### Complete List of Stuttering Types

1. `entity.EntityType` → `entity.Type`
2. `docs.DocsProcessor` → `docs.Processor`
3. `spec.SpecProcessor` → `spec.Processor`
4. `decision.DecisionStatus` → `decision.Status`
5. `decision.DecisionEntity` → `decision.Entity`
6. `decision.DecisionConsequences` → `decision.Consequences`
7. `decision.DecisionProcessor` → `decision.Processor`
8. `task.TaskFile` → `task.File`
9. `task.TaskProcessor` → `task.Processor`
10. `task.TaskMapping` → `task.Mapping`
11. `discussion.DiscussionProcessorConfig` → `discussion.ProcessorConfig`
12. `discussion.DiscussionProcessor` → `discussion.Processor`
13. `graphql.GraphQLServer` → `graphql.Server`
14. `github.GitHubPRSyncConfig` → `github.PRSyncConfig`
15. `github.GitHubPRSync` → `github.PRSync`
16. `github.GitHubPullRequest` → `github.PullRequest`
17. `github.GitHubPRReview` → `github.PRReview`
18. `github.GitHubIssue` → `github.Issue`
19. `github.GitHubDiscussion` → `github.Discussion`
20. `github.GitHubDiscussionComment` → `github.DiscussionComment`
21. `issue.IssueProcessorConfig` → `issue.ProcessorConfig`
22. `issue.IssueProcessor` → `issue.Processor`
23. `issue.IssueRef` → `issue.Ref`
24. `pr.PRProcessorConfig` → `pr.ProcessorConfig`
25. `pr.PRProcessor` → `pr.Processor`
... (37 total)

Plus 1 missing comment for `Resolver` type.

## Why No .revive.toml?

Revive doesn't support file exclusions in TOML config - only via command-line flags.
The default revive rules are appropriate for this project, so we use command-line
flags rather than a config file.

## Fixing Stuttering Names

**WARNING:** Fixing stuttering names requires:
- Renaming types across the codebase
- Updating all imports and references
- This is a BREAKING change for any external consumers

Before proceeding, ensure:
1. All tests pass
2. You have a clear understanding of the impact
3. You communicate the breaking changes appropriately

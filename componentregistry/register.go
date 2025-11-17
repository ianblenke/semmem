// Package componentregistry provides component registration for SemMem.
package componentregistry

import (
	"errors"

	"github.com/c360/semstreams/component"
	pkgerrors "github.com/c360/semstreams/errors"

	// Component imports
	"github.com/c360/semmem/input/filewatcher"
	// "github.com/c360/semmem/input/github"
	"github.com/c360/semmem/processor/spec"
	"github.com/c360/semmem/processor/docs"
	"github.com/c360/semmem/processor/decision"
	"github.com/c360/semmem/processor/task"
	// "github.com/c360/semmem/processor/issue"
	// "github.com/c360/semmem/processor/discussion"
	// "github.com/c360/semmem/processor/pr"
	"github.com/c360/semmem/output/graphql"
	"github.com/c360/semmem/output/mcp"
)

// Register registers all SemMem components with the provided registry.
//
// This includes:
//
// Input Components:
//   - FileWatcher: Monitor filesystem directories for changes
//   - GitHubIssueSync: Sync GitHub Issues via REST API
//   - GitHubDiscussionSync: Sync GitHub Discussions via GraphQL API
//   - GitHubPRSync: Sync GitHub Pull Requests via GraphQL API
//
// Processor Components:
//   - SpecProcessor: Parse specification markdown files
//   - DocsProcessor: Parse documentation files
//   - DecisionProcessor: Parse Architectural Decision Records (ADRs)
//   - TaskProcessor: Process spec-kit task checklists and create GitHub issues
//   - IssueProcessor: Extract issue entities and relationships
//   - DiscussionProcessor: Extract discussion entities and comments
//   - PRProcessor: Extract PR entities and reviews
//
// Output Components:
//   - GraphQLServer: GraphQL API for querying the semantic graph
//   - MCPServer: Model Context Protocol server for AI agents
//
// Note: Storage components (GraphProcessor, IndexEngine, ObjectStore) are
// provided by SemStreams core and registered by semstreams/componentregistry.
func Register(registry *component.Registry) error {
	// CRITICAL: Nil registry is a programming error (fatal), not invalid input
	if registry == nil {
		return pkgerrors.WrapFatal(
			errors.New("registry cannot be nil"),
			"SemMemComponentRegistry", "Register", "registry validation")
	}

	// Input Components
	if err := filewatcher.Register(registry); err != nil {
		return pkgerrors.WrapInvalid(err, "SemMemComponentRegistry", "Register", "FileWatcher input component registration")
	}
	//
	// if err := github.RegisterIssueSync(registry); err != nil {
	// 	return pkgerrors.WrapInvalid(err, "SemMemComponentRegistry", "Register", "GitHubIssueSync input component registration")
	// }
	//
	// if err := github.RegisterDiscussionSync(registry); err != nil {
	// 	return pkgerrors.WrapInvalid(err, "SemMemComponentRegistry", "Register", "GitHubDiscussionSync input component registration")
	// }
	//
	// if err := github.RegisterPRSync(registry); err != nil {
	// 	return pkgerrors.WrapInvalid(err, "SemMemComponentRegistry", "Register", "GitHubPRSync input component registration")
	// }

	// Processor Components
	if err := spec.Register(registry); err != nil {
		return pkgerrors.WrapInvalid(err, "SemMemComponentRegistry", "Register", "SpecProcessor component registration")
	}

	if err := docs.Register(registry); err != nil {
		return pkgerrors.WrapInvalid(err, "SemMemComponentRegistry", "Register", "DocsProcessor component registration")
	}

	if err := decision.Register(registry); err != nil {
		return pkgerrors.WrapInvalid(err, "SemMemComponentRegistry", "Register", "DecisionProcessor component registration")
	}

	if err := task.Register(registry); err != nil {
		return pkgerrors.WrapInvalid(err, "SemMemComponentRegistry", "Register", "TaskProcessor component registration")
	}

	// if err := issue.Register(registry); err != nil {
	// 	return pkgerrors.WrapInvalid(err, "SemMemComponentRegistry", "Register", "IssueProcessor component registration")
	// }
	//
	// if err := discussion.Register(registry); err != nil {
	// 	return pkgerrors.WrapInvalid(err, "SemMemComponentRegistry", "Register", "DiscussionProcessor component registration")
	// }
	//
	// if err := pr.Register(registry); err != nil {
	// 	return pkgerrors.WrapInvalid(err, "SemMemComponentRegistry", "Register", "PRProcessor component registration")
	// }

	// Output Components
	if err := graphql.Register(registry); err != nil {
		return pkgerrors.WrapInvalid(err, "SemMemComponentRegistry", "Register", "GraphQLServer output component registration")
	}

	if err := mcp.Register(registry); err != nil {
		return pkgerrors.WrapInvalid(err, "SemMemComponentRegistry", "Register", "MCPServer output component registration")
	}

	return nil
}

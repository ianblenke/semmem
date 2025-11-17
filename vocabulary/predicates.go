package vocabulary

// SemMem Vocabulary: Predicates for semantic relationships in GitHub repositories
//
// All predicates follow SemStreams' three-level dotted notation: domain.category.action
// - domain: "github" (the data source/domain)
// - category: entity type (spec, doc, issue, discussion, pr, code, decision)
// - action: the relationship/operation (depends, implements, references, etc.)
//
// This maintains consistency with SemStreams framework patterns:
// - No underscores (all lowercase with dots only)
// - Three levels enable NATS wildcard queries: "github.spec.*" finds all spec predicates
// - Human readable: "github.issue.implements" is clear and semantic
// - Domain scoped: GitHub domain predicates are distinct from sensor/geo/time domains
//
// Design principles from SemStreams:
//   - Consistent with EntityType.Key(), MessageType.Key(), and EntityID.Key() patterns
//   - Enables querying across categories: "github.*.implements" finds all implementation relationships
//   - No special characters except dots for level separation

const (
	// Spec Predicates (Phase 1)

	// SpecDepends indicates a spec depends on another spec
	// Example: spec A github.spec.depends spec B (A requires B to be implemented first)
	SpecDepends = "github.spec.depends"

	// SpecImplements indicates a spec implements a requirement or decision
	// Example: auth-spec github.spec.implements requirement-001
	SpecImplements = "github.spec.implements"

	// SpecSupersedes indicates a newer spec version replaces an older one
	// Example: auth-spec-v2 github.spec.supersedes auth-spec-v1
	SpecSupersedes = "github.spec.supersedes"

	// SpecReferences indicates a spec references another spec
	// Example: integration-spec github.spec.references auth-spec
	SpecReferences = "github.spec.references"

	// SpecRelated indicates a general relationship between specs
	// Example: storage-spec github.spec.related caching-spec
	SpecRelated = "github.spec.related"

	// Doc Predicates (Phase 1)

	// DocReferences indicates a doc references a spec, issue, code, or another doc
	// Example: getting-started-doc github.doc.references auth-spec
	DocReferences = "github.doc.references"

	// DocDescribes indicates a doc describes code, spec, or feature
	// Example: api-guide github.doc.describes GraphQLServer code
	DocDescribes = "github.doc.describes"

	// DocSupersedes indicates a newer doc replaces an older one
	// Example: new-guide github.doc.supersedes old-guide
	DocSupersedes = "github.doc.supersedes"

	// Issue Predicates (Phase 2)

	// IssueImplements indicates an issue implements a spec
	// Example: issue #42 github.issue.implements auth-spec
	IssueImplements = "github.issue.implements"

	// IssueReferences indicates an issue references a spec, doc, or another issue
	// Example: issue #42 github.issue.references spec
	IssueReferences = "github.issue.references"

	// IssueRelated indicates an issue is related to another issue
	// Example: issue #42 github.issue.related issue #43
	IssueRelated = "github.issue.related"

	// IssueBlockedby indicates an issue is blocked by another issue
	// Example: issue #42 github.issue.blockedby issue #41
	IssueBlockedby = "github.issue.blockedby"

	// IssueBlocks indicates an issue blocks another issue (inverse of blockedby)
	// Example: issue #41 github.issue.blocks issue #42
	IssueBlocks = "github.issue.blocks"

	// IssueDuplicate indicates an issue is a duplicate
	// Example: issue #43 github.issue.duplicate issue #42
	IssueDuplicate = "github.issue.duplicate"

	// Discussion Predicates (Phase 2)

	// DiscussionAbout indicates a discussion is about a spec, issue, or feature
	// Example: discussion #15 github.discussion.about auth-spec
	DiscussionAbout = "github.discussion.about"

	// DiscussionAnswered indicates which comment answered a Q&A discussion
	// Example: discussion #15 github.discussion.answered comment-123
	DiscussionAnswered = "github.discussion.answered"

	// DiscussionReferences indicates a discussion references a spec, issue, or PR
	// Example: discussion #15 github.discussion.references issue #42
	DiscussionReferences = "github.discussion.references"

	// DiscussionRelated indicates a discussion is related to another discussion
	// Example: discussion #15 github.discussion.related discussion #16
	DiscussionRelated = "github.discussion.related"

	// PR Predicates (Phase 2)

	// PRImplements indicates a PR implements a spec
	// Example: PR #123 github.pr.implements auth-spec
	PRImplements = "github.pr.implements"

	// PRFixes indicates a PR fixes an issue
	// Example: PR #123 github.pr.fixes issue #42
	PRFixes = "github.pr.fixes"

	// PRDiscussed indicates a PR was discussed in a discussion
	// Example: PR #123 github.pr.discussed discussion #15
	PRDiscussed = "github.pr.discussed"

	// PRReferences indicates a PR references a spec, issue, or discussion
	// Example: PR #123 github.pr.references spec
	PRReferences = "github.pr.references"

	// PRModifies indicates a PR modifies code
	// Example: PR #123 github.pr.modifies code.natsclient.Client
	PRModifies = "github.pr.modifies"

	// PRRelated indicates a PR is related to another PR
	// Example: PR #123 github.pr.related PR #124
	PRRelated = "github.pr.related"

	// Code Predicates (Phase 3)

	// CodeImplements indicates code implements a spec or interface
	// Example: code.natsclient.Client github.code.implements connection-spec
	CodeImplements = "github.code.implements"

	// CodeUsedby indicates code is used by other code
	// Example: code.natsclient.Client github.code.usedby code.graph.Processor
	CodeUsedby = "github.code.usedby"

	// CodeUses indicates code uses other code
	// Example: code.graph.Processor github.code.uses code.natsclient.Client
	CodeUses = "github.code.uses"

	// CodeDocumented indicates code is documented in a doc
	// Example: code.natsclient.Client github.code.documented api-guide
	CodeDocumented = "github.code.documented"

	// CodeModifiedby indicates code was modified by a PR
	// Example: code.natsclient.Client github.code.modifiedby PR #123
	CodeModifiedby = "github.code.modifiedby"

	// Decision Predicates (Phase 4)

	// DecisionImpacts indicates a decision impacts specs, code, or architecture
	// Example: decision use-nats github.decision.impacts code.natsclient
	DecisionImpacts = "github.decision.impacts"

	// DecisionSupersedes indicates a newer decision replaces an older one
	// Example: decision-002 github.decision.supersedes decision-001
	DecisionSupersedes = "github.decision.supersedes"

	// DecisionSupersededby indicates a decision was superseded (inverse)
	// Example: decision-001 github.decision.supersededby decision-002
	DecisionSupersededby = "github.decision.supersededby"

	// DecisionReferences indicates a decision references specs, issues, or discussions
	// Example: decision use-nats github.decision.references storage-spec
	DecisionReferences = "github.decision.references"

	// DecisionImplementedby indicates a decision is implemented by code or specs
	// Example: decision use-nats github.decision.implementedby code.natsclient
	DecisionImplementedby = "github.decision.implementedby"
)

// Deprecated constants for backward compatibility during migration
// These will be removed in v2.0.0
const (
	// Deprecated: Use SpecDepends instead
	SpecDependsOn = SpecDepends

	// Deprecated: Use SpecRelated instead
	SpecRelatedTo = SpecRelated

	// Deprecated: Use IssueRelated instead
	IssueRelatedTo = IssueRelated

	// Deprecated: Use IssueBlockedby instead
	IssueBlockedBy = IssueBlockedby

	// Deprecated: Use IssueDuplicate instead
	IssueDuplicateOf = IssueDuplicate

	// Deprecated: Use DiscussionAnswered instead
	DiscussionAnsweredBy = DiscussionAnswered

	// Deprecated: Use DiscussionRelated instead
	DiscussionRelatedTo = DiscussionRelated

	// Deprecated: Use PRDiscussed instead
	PRDiscussedIn = PRDiscussed

	// Deprecated: Use PRRelated instead
	PRRelatedTo = PRRelated

	// Deprecated: Use CodeUsedby instead
	CodeUsedBy = CodeUsedby

	// Deprecated: Use CodeDocumented instead
	CodeDocumentedIn = CodeDocumented

	// Deprecated: Use CodeModifiedby instead
	CodeModifiedBy = CodeModifiedby

	// Deprecated: Use DecisionSupersededby instead
	DecisionSupersededBy = DecisionSupersededby

	// Deprecated: Use DecisionImplementedby instead
	DecisionImplementedBy = DecisionImplementedby
)

// PredicateInfo describes a predicate for documentation and validation
type PredicateInfo struct {
	Predicate   string // The predicate constant
	Category    string // Entity category (spec, doc, issue, etc)
	Description string // Human-readable description
	Inverse     string // Inverse predicate (if applicable)
}

// AllPredicates returns all defined predicates with their metadata
func AllPredicates() []PredicateInfo {
	return []PredicateInfo{
		// Spec predicates
		{SpecDepends, "spec", "Spec depends on another spec", ""},
		{SpecImplements, "spec", "Spec implements a requirement", ""},
		{SpecSupersedes, "spec", "Spec supersedes an older version", ""},
		{SpecReferences, "spec", "Spec references another spec", ""},
		{SpecRelated, "spec", "Spec related to another spec", ""},

		// Doc predicates
		{DocReferences, "doc", "Doc references spec/issue/code", ""},
		{DocDescribes, "doc", "Doc describes code/spec/feature", ""},
		{DocSupersedes, "doc", "Doc supersedes older version", ""},

		// Issue predicates
		{IssueImplements, "issue", "Issue implements a spec", ""},
		{IssueReferences, "issue", "Issue references spec/doc/issue", ""},
		{IssueRelated, "issue", "Issue related to another issue", ""},
		{IssueBlockedby, "issue", "Issue blocked by another", IssueBlocks},
		{IssueBlocks, "issue", "Issue blocks another", IssueBlockedby},
		{IssueDuplicate, "issue", "Issue is duplicate", ""},

		// Discussion predicates
		{DiscussionAbout, "discussion", "Discussion about spec/issue", ""},
		{DiscussionAnswered, "discussion", "Discussion answered by comment", ""},
		{DiscussionReferences, "discussion", "Discussion references spec/issue/PR", ""},
		{DiscussionRelated, "discussion", "Discussion related to another", ""},

		// PR predicates
		{PRImplements, "pr", "PR implements a spec", ""},
		{PRFixes, "pr", "PR fixes an issue", ""},
		{PRDiscussed, "pr", "PR discussed in discussion", ""},
		{PRReferences, "pr", "PR references spec/issue/discussion", ""},
		{PRModifies, "pr", "PR modifies code", CodeModifiedby},
		{PRRelated, "pr", "PR related to another PR", ""},

		// Code predicates
		{CodeImplements, "code", "Code implements spec/interface", ""},
		{CodeUsedby, "code", "Code used by other code", CodeUses},
		{CodeUses, "code", "Code uses other code", CodeUsedby},
		{CodeDocumented, "code", "Code documented in doc", ""},
		{CodeModifiedby, "code", "Code modified by PR", PRModifies},

		// Decision predicates
		{DecisionImpacts, "decision", "Decision impacts specs/code", ""},
		{DecisionSupersedes, "decision", "Decision supersedes older", DecisionSupersededby},
		{DecisionSupersededby, "decision", "Decision superseded by newer", DecisionSupersedes},
		{DecisionReferences, "decision", "Decision references specs/issues", ""},
		{DecisionImplementedby, "decision", "Decision implemented by code/specs", ""},
	}
}

// ValidatePredicate checks if a predicate is defined in the vocabulary
func ValidatePredicate(predicate string) bool {
	for _, info := range AllPredicates() {
		if info.Predicate == predicate {
			return true
		}
	}
	return false
}

// GetPredicateInfo returns metadata for a predicate
func GetPredicateInfo(predicate string) (PredicateInfo, bool) {
	for _, info := range AllPredicates() {
		if info.Predicate == predicate {
			return info, true
		}
	}
	return PredicateInfo{}, false
}

// GetPredicatesByCategory returns all predicates for a given category
func GetPredicatesByCategory(category string) []PredicateInfo {
	var predicates []PredicateInfo
	for _, info := range AllPredicates() {
		if info.Category == category {
			predicates = append(predicates, info)
		}
	}
	return predicates
}

// IsValidPredicate checks if a predicate follows the three-level dotted notation
// matching SemStreams pattern: domain.category.action
func IsValidPredicate(predicate string) bool {
	if predicate == "" {
		return false
	}

	// Count dots to ensure three-level structure
	dotCount := 0
	for _, char := range predicate {
		if char == '.' {
			dotCount++
		}
	}

	// Must have exactly 2 dots for three levels
	return dotCount == 2
}

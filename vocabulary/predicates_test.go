package vocabulary

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPredicateFormat(t *testing.T) {
	// Test that all predicates follow the {domain}.{category}.{action} pattern (three-level)
	predicates := AllPredicates()

	for _, info := range predicates {
		parts := strings.Split(info.Predicate, ".")
		assert.Len(t, parts, 3, "Predicate %s should have format domain.category.action", info.Predicate)

		domain := parts[0]
		category := parts[1]
		action := parts[2]

		assert.NotEmpty(t, domain, "Predicate %s should have non-empty domain", info.Predicate)
		assert.NotEmpty(t, category, "Predicate %s should have non-empty category", info.Predicate)
		assert.NotEmpty(t, action, "Predicate %s should have non-empty action", info.Predicate)

		// Domain should be "github" for semmem predicates
		assert.Equal(t, "github", domain, "Predicate %s should have 'github' domain", info.Predicate)

		// Category should match one of the valid categories
		validCategories := []string{"spec", "doc", "issue", "discussion", "pr", "code", "decision"}
		assert.Contains(t, validCategories, category, "Predicate %s has invalid category", info.Predicate)
	}
}

func TestIsValidPredicate(t *testing.T) {
	tests := []struct {
		name      string
		predicate string
		valid     bool
	}{
		{
			name:      "valid three-level predicate",
			predicate: "github.spec.depends",
			valid:     true,
		},
		{
			name:      "valid doc predicate",
			predicate: "github.doc.references",
			valid:     true,
		},
		{
			name:      "valid issue predicate",
			predicate: "github.issue.implements",
			valid:     true,
		},
		{
			name:      "invalid two-level predicate",
			predicate: "spec.depends",
			valid:     false,
		},
		{
			name:      "invalid one-level predicate",
			predicate: "predicate",
			valid:     false,
		},
		{
			name:      "invalid four-level predicate",
			predicate: "github.spec.depends.on",
			valid:     false,
		},
		{
			name:      "empty predicate",
			predicate: "",
			valid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsValidPredicate(tt.predicate)
			assert.Equal(t, tt.valid, result)
		})
	}
}

func TestValidatePredicate(t *testing.T) {
	tests := []struct {
		name      string
		predicate string
		valid     bool
	}{
		{
			name:      "valid spec predicate",
			predicate: SpecDepends,
			valid:     true,
		},
		{
			name:      "valid doc predicate",
			predicate: DocReferences,
			valid:     true,
		},
		{
			name:      "valid issue predicate",
			predicate: IssueImplements,
			valid:     true,
		},
		{
			name:      "invalid predicate",
			predicate: "invalid.predicate",
			valid:     false,
		},
		{
			name:      "empty predicate",
			predicate: "",
			valid:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidatePredicate(tt.predicate)
			assert.Equal(t, tt.valid, result)
		})
	}
}

func TestGetPredicateInfo(t *testing.T) {
	tests := []struct {
		name      string
		predicate string
		found     bool
	}{
		{
			name:      "existing predicate",
			predicate: SpecDepends,
			found:     true,
		},
		{
			name:      "deprecated predicate alias",
			predicate: SpecDependsOn,
			found:     true,
		},
		{
			name:      "non-existing predicate",
			predicate: "invalid.predicate",
			found:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, found := GetPredicateInfo(tt.predicate)

			assert.Equal(t, tt.found, found)

			if found {
				assert.Equal(t, tt.predicate, info.Predicate)
				assert.NotEmpty(t, info.Description)
			}
		})
	}
}

func TestGetPredicatesByCategory(t *testing.T) {
	tests := []struct {
		name     string
		category string
		minCount int // Minimum expected predicates
	}{
		{
			name:     "spec category",
			category: "spec",
			minCount: 5,
		},
		{
			name:     "doc category",
			category: "doc",
			minCount: 3,
		},
		{
			name:     "issue category",
			category: "issue",
			minCount: 6,
		},
		{
			name:     "discussion category",
			category: "discussion",
			minCount: 4,
		},
		{
			name:     "pr category",
			category: "pr",
			minCount: 6,
		},
		{
			name:     "code category",
			category: "code",
			minCount: 5,
		},
		{
			name:     "decision category",
			category: "decision",
			minCount: 5,
		},
		{
			name:     "invalid category",
			category: "invalid",
			minCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			predicates := GetPredicatesByCategory(tt.category)

			assert.GreaterOrEqual(t, len(predicates), tt.minCount,
				"Category %s should have at least %d predicates", tt.category, tt.minCount)

			// Verify all predicates belong to the category
			for _, pred := range predicates {
				assert.Equal(t, tt.category, pred.Category)
			}
		})
	}
}

func TestPredicateInverses(t *testing.T) {
	// Test that inverse relationships are properly defined
	tests := []struct {
		name    string
		forward string
		inverse string
	}{
		{
			name:    "issue blocks/blockedby",
			forward: IssueBlocks,
			inverse: IssueBlockedby,
		},
		{
			name:    "code uses/usedby",
			forward: CodeUses,
			inverse: CodeUsedby,
		},
		{
			name:    "decision supersedes/supersededby",
			forward: DecisionSupersedes,
			inverse: DecisionSupersededby,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			forwardInfo, found := GetPredicateInfo(tt.forward)
			require.True(t, found, "Forward predicate should exist")

			inverseInfo, found := GetPredicateInfo(tt.inverse)
			require.True(t, found, "Inverse predicate should exist")

			// Verify inverse relationships
			assert.Equal(t, tt.inverse, forwardInfo.Inverse, "Forward predicate should reference inverse")
			assert.Equal(t, tt.forward, inverseInfo.Inverse, "Inverse predicate should reference forward")
		})
	}
}

func TestAllPredicates(t *testing.T) {
	predicates := AllPredicates()

	// Should have a reasonable number of predicates
	assert.Greater(t, len(predicates), 30, "Should have many predicates defined")

	// Check for uniqueness
	seen := make(map[string]bool)
	for _, pred := range predicates {
		assert.False(t, seen[pred.Predicate], "Predicate %s should be unique", pred.Predicate)
		seen[pred.Predicate] = true

		// Verify structure
		assert.NotEmpty(t, pred.Predicate, "Predicate constant should not be empty")
		assert.NotEmpty(t, pred.Category, "Predicate category should not be empty")
		assert.NotEmpty(t, pred.Description, "Predicate description should not be empty")

		// Verify three-level format
		parts := strings.Split(pred.Predicate, ".")
		assert.Len(t, parts, 3, "Predicate %s should have three-level format", pred.Predicate)
	}
}

func TestSpecPredicates(t *testing.T) {
	// Verify all spec predicates are defined and accessible (new three-level format)
	assert.Equal(t, "github.spec.depends", SpecDepends)
	assert.Equal(t, "github.spec.implements", SpecImplements)
	assert.Equal(t, "github.spec.supersedes", SpecSupersedes)
	assert.Equal(t, "github.spec.references", SpecReferences)
	assert.Equal(t, "github.spec.related", SpecRelated)

	// Verify deprecated aliases still work
	assert.Equal(t, SpecDepends, SpecDependsOn)
	assert.Equal(t, SpecRelated, SpecRelatedTo)
}

func TestDocPredicates(t *testing.T) {
	// Verify all doc predicates are defined and accessible (new three-level format)
	assert.Equal(t, "github.doc.references", DocReferences)
	assert.Equal(t, "github.doc.describes", DocDescribes)
	assert.Equal(t, "github.doc.supersedes", DocSupersedes)
}

func TestIssuePredicates(t *testing.T) {
	// Verify all issue predicates are defined and accessible (new three-level format)
	assert.Equal(t, "github.issue.implements", IssueImplements)
	assert.Equal(t, "github.issue.references", IssueReferences)
	assert.Equal(t, "github.issue.related", IssueRelated)
	assert.Equal(t, "github.issue.blockedby", IssueBlockedby)
	assert.Equal(t, "github.issue.blocks", IssueBlocks)
	assert.Equal(t, "github.issue.duplicate", IssueDuplicate)

	// Verify deprecated aliases still work
	assert.Equal(t, IssueRelated, IssueRelatedTo)
	assert.Equal(t, IssueBlockedby, IssueBlockedBy)
	assert.Equal(t, IssueDuplicate, IssueDuplicateOf)
}

func TestDiscussionPredicates(t *testing.T) {
	// Verify all discussion predicates are defined and accessible (new three-level format)
	assert.Equal(t, "github.discussion.about", DiscussionAbout)
	assert.Equal(t, "github.discussion.answered", DiscussionAnswered)
	assert.Equal(t, "github.discussion.references", DiscussionReferences)
	assert.Equal(t, "github.discussion.related", DiscussionRelated)

	// Verify deprecated aliases still work
	assert.Equal(t, DiscussionAnswered, DiscussionAnsweredBy)
	assert.Equal(t, DiscussionRelated, DiscussionRelatedTo)
}

func TestPRPredicates(t *testing.T) {
	// Verify all PR predicates are defined and accessible (new three-level format)
	assert.Equal(t, "github.pr.implements", PRImplements)
	assert.Equal(t, "github.pr.fixes", PRFixes)
	assert.Equal(t, "github.pr.discussed", PRDiscussed)
	assert.Equal(t, "github.pr.references", PRReferences)
	assert.Equal(t, "github.pr.modifies", PRModifies)
	assert.Equal(t, "github.pr.related", PRRelated)

	// Verify deprecated aliases still work
	assert.Equal(t, PRDiscussed, PRDiscussedIn)
	assert.Equal(t, PRRelated, PRRelatedTo)
}

func TestCodePredicates(t *testing.T) {
	// Verify all code predicates are defined and accessible (new three-level format)
	assert.Equal(t, "github.code.implements", CodeImplements)
	assert.Equal(t, "github.code.usedby", CodeUsedby)
	assert.Equal(t, "github.code.uses", CodeUses)
	assert.Equal(t, "github.code.documented", CodeDocumented)
	assert.Equal(t, "github.code.modifiedby", CodeModifiedby)

	// Verify deprecated aliases still work
	assert.Equal(t, CodeUsedby, CodeUsedBy)
	assert.Equal(t, CodeDocumented, CodeDocumentedIn)
	assert.Equal(t, CodeModifiedby, CodeModifiedBy)
}

func TestDecisionPredicates(t *testing.T) {
	// Verify all decision predicates are defined and accessible (new three-level format)
	assert.Equal(t, "github.decision.impacts", DecisionImpacts)
	assert.Equal(t, "github.decision.supersedes", DecisionSupersedes)
	assert.Equal(t, "github.decision.supersededby", DecisionSupersededby)
	assert.Equal(t, "github.decision.references", DecisionReferences)
	assert.Equal(t, "github.decision.implementedby", DecisionImplementedby)

	// Verify deprecated aliases still work
	assert.Equal(t, DecisionSupersededby, DecisionSupersededBy)
	assert.Equal(t, DecisionImplementedby, DecisionImplementedBy)
}

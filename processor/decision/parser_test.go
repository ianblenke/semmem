package decision

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseDecision_YAMLFrontmatter(t *testing.T) {
	content := []byte(`---
title: Use GraphQL for Query Interface
status: accepted
date: 2025-11-10
context: SemMem Query Layer
decision_makers:
  - Alice
  - Bob
consulted:
  - Carol
informed:
  - Dev Team
---

# Use GraphQL for Query Interface

## Decision

We will use GraphQL as the primary query interface.

## Rationale

GraphQL solves under/over-fetching elegantly.

## Consequences

### Positive
- Token-efficient queries
- Standard protocol

### Negative
- Server complexity
- Query depth limits

## References

- Spec: [Authentication](../../specs/auth.md)
- Implements: #42
- Related: /discussions/10
`)

	modTime := time.Now()
	parsed, err := ParseDecision(content, "docs/decisions/001-graphql.md", modTime)
	require.NoError(t, err)
	require.NotNil(t, parsed)

	// Verify entity
	assert.Equal(t, "Use GraphQL for Query Interface", parsed.Entity.Title)
	assert.Equal(t, DecisionAccepted, parsed.Entity.Status)
	assert.Equal(t, "2025-11-10", parsed.Entity.Date.Format("2006-01-02"))
	assert.Equal(t, "SemMem Query Layer", parsed.Entity.Context)
	assert.Contains(t, parsed.Entity.Decision, "GraphQL as the primary query interface")
	assert.Contains(t, parsed.Entity.Rationale, "under/over-fetching")

	// Verify decision makers
	assert.Len(t, parsed.Entity.DecisionMakers, 2)
	assert.Contains(t, parsed.Entity.DecisionMakers, "Alice")
	assert.Contains(t, parsed.Entity.DecisionMakers, "Bob")

	// Verify consulted/informed
	assert.Len(t, parsed.Entity.Consulted, 1)
	assert.Contains(t, parsed.Entity.Consulted, "Carol")
	assert.Len(t, parsed.Entity.Informed, 1)
	assert.Contains(t, parsed.Entity.Informed, "Dev Team")

	// Verify consequences
	assert.Len(t, parsed.Entity.Consequences.Positive, 2)
	assert.Contains(t, parsed.Entity.Consequences.Positive[0], "Token-efficient")
	assert.Contains(t, parsed.Entity.Consequences.Positive[1], "Standard protocol")

	assert.Len(t, parsed.Entity.Consequences.Negative, 2)
	assert.Contains(t, parsed.Entity.Consequences.Negative[0], "Server complexity")
	assert.Contains(t, parsed.Entity.Consequences.Negative[1], "Query depth limits")

	// Verify references
	assert.Len(t, parsed.SpecRefs, 1)
	assert.Contains(t, parsed.SpecRefs[0], "specs/auth.md")

	assert.Len(t, parsed.IssueRefs, 1)
	assert.Equal(t, "42", parsed.IssueRefs[0])

	assert.Len(t, parsed.DiscussionRefs, 1)
	assert.Equal(t, "10", parsed.DiscussionRefs[0])
}

func TestParseDecision_BoldFields(t *testing.T) {
	content := []byte(`# ADR 001: Use GraphQL for Query Interface

**Status**: Accepted
**Date**: 2025-11-10
**Supersedes**: ADR-005
**Superseded by**: ADR-015

## Context

We need an efficient query interface for AI agents...

## Decision

We will use GraphQL as the primary query interface.

## Consequences

### Positive
- Token-efficient queries

### Negative
- Server complexity

## References

Implements #42
`)

	modTime := time.Now()
	parsed, err := ParseDecision(content, "docs/decisions/001-graphql.md", modTime)
	require.NoError(t, err)
	require.NotNil(t, parsed)

	// Verify entity
	assert.Equal(t, "ADR 001: Use GraphQL for Query Interface", parsed.Entity.Title)
	assert.Equal(t, DecisionAccepted, parsed.Entity.Status)
	assert.Equal(t, "2025-11-10", parsed.Entity.Date.Format("2006-01-02"))
	assert.Contains(t, parsed.Entity.Context, "efficient query interface")

	// Verify supersedes
	assert.Len(t, parsed.Supersedes, 1)
	assert.Equal(t, "ADR-005", parsed.Supersedes[0])
	assert.Equal(t, "ADR-015", parsed.SupersededBy)
}

func TestParseDecision_MinimalFormat(t *testing.T) {
	content := []byte(`# Use GraphQL

We decided to use GraphQL.

See [Auth Spec](../specs/auth.md) for details.
Implements #42
`)

	modTime := time.Now()
	parsed, err := ParseDecision(content, "docs/decisions/graphql.md", modTime)
	require.NoError(t, err)
	require.NotNil(t, parsed)

	// Verify entity
	assert.Equal(t, "Use GraphQL", parsed.Entity.Title)
	assert.Equal(t, DecisionProposed, parsed.Entity.Status) // Default status

	// Verify references still detected
	assert.Len(t, parsed.SpecRefs, 1)
	assert.Len(t, parsed.IssueRefs, 1)
}

func TestParseDecision_MixedFormats(t *testing.T) {
	// YAML frontmatter with bold fields in body
	content := []byte(`---
title: Mixed Format Decision
status: proposed
---

# Different Title (should be ignored)

**Status**: accepted

## Decision

Use mixed format parsing.
`)

	modTime := time.Now()
	parsed, err := ParseDecision(content, "docs/decisions/mixed.md", modTime)
	require.NoError(t, err)
	require.NotNil(t, parsed)

	// YAML frontmatter takes precedence for title
	assert.Equal(t, "Mixed Format Decision", parsed.Entity.Title)

	// Bold field overrides frontmatter status
	assert.Equal(t, DecisionAccepted, parsed.Entity.Status)
}

func TestExtractConsequences(t *testing.T) {
	content := []byte(`## Consequences

### Positive
- Fast queries
- Standard protocol
- Good tooling

### Negative
- Server complexity
- Learning curve

### Neutral
- Requires GraphQL knowledge
- Different from REST
`)

	entity := Entity{}
	extractConsequences(content, &entity)

	assert.Len(t, entity.Consequences.Positive, 3)
	assert.Contains(t, entity.Consequences.Positive[0], "Fast queries")
	assert.Contains(t, entity.Consequences.Positive[1], "Standard protocol")
	assert.Contains(t, entity.Consequences.Positive[2], "Good tooling")

	assert.Len(t, entity.Consequences.Negative, 2)
	assert.Contains(t, entity.Consequences.Negative[0], "Server complexity")
	assert.Contains(t, entity.Consequences.Negative[1], "Learning curve")

	assert.Len(t, entity.Consequences.Neutral, 2)
	assert.Contains(t, entity.Consequences.Neutral[0], "GraphQL knowledge")
	assert.Contains(t, entity.Consequences.Neutral[1], "Different from REST")
}

func TestDetectSupersedes(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected []string
	}{
		{
			name:     "Bold field format",
			content:  "**Supersedes**: ADR-005",
			expected: []string{"ADR-005"},
		},
		{
			name:     "No colon",
			content:  "Supersedes ADR-005",
			expected: []string{"ADR-005"},
		},
		{
			name:     "Multiple supersedes",
			content:  "Supersedes ADR-005 and ADR-010",
			expected: []string{"ADR-005", "ADR-010"},
		},
		{
			name:     "No supersedes",
			content:  "This is a new decision",
			expected: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := detectSupersedes([]byte(tt.content))
			assert.ElementsMatch(t, tt.expected, result)
		})
	}
}

func TestDetectSupersededBy(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected string
	}{
		{
			name:     "Bold field format",
			content:  "**Superseded by**: ADR-015",
			expected: "ADR-015",
		},
		{
			name:     "No colon",
			content:  "Superseded by ADR-015",
			expected: "ADR-015",
		},
		{
			name:     "No superseded by",
			content:  "This is current",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := detectSupersededBy([]byte(tt.content))
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestDetectSpecReferences(t *testing.T) {
	content := []byte(`
Related specifications:
- [Auth Spec](../specs/auth.md)
- [Storage Spec](./storage-spec.md)
- [Other Doc](../docs/guide.md) (should be ignored)
`)

	refs := detectSpecReferences(content)
	assert.Len(t, refs, 2)
	assert.Contains(t, refs, "../specs/auth.md")
	assert.Contains(t, refs, "./storage-spec.md")
}

func TestDetectIssueReferences(t *testing.T) {
	content := []byte(`
Implements #42
See also GH-123
Related to #456 and GH-789
`)

	refs := detectIssueReferences(content)
	assert.Len(t, refs, 4)
	assert.Contains(t, refs, "42")
	assert.Contains(t, refs, "123")
	assert.Contains(t, refs, "456")
	assert.Contains(t, refs, "789")
}

func TestDetectDiscussionReferences(t *testing.T) {
	content := []byte(`
Discussed in /discussions/10
See /discussions/25 for details
`)

	refs := detectDiscussionReferences(content)
	assert.Len(t, refs, 2)
	assert.Contains(t, refs, "10")
	assert.Contains(t, refs, "25")
}

func TestDetectPRReferences(t *testing.T) {
	content := []byte(`
Implemented in /pull/123
See also /pulls/456
`)

	refs := detectPRReferences(content)
	assert.Len(t, refs, 2)
	assert.Contains(t, refs, "123")
	assert.Contains(t, refs, "456")
}

func TestGenerateIDFromPath(t *testing.T) {
	tests := []struct {
		path     string
		expected string
	}{
		{
			path:     "docs/decisions/001-graphql.md",
			expected: "001-graphql",
		},
		{
			path:     "/absolute/path/to/ADR-042-feature.md",
			expected: "adr-042-feature",
		},
		{
			path:     "simple.md",
			expected: "simple",
		},
		{
			path:     "with spaces and CAPS.md",
			expected: "with-spaces-and-caps",
		},
		{
			path:     "multiple---dashes.md",
			expected: "multiple-dashes",
		},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			result := generateIDFromPath(tt.path)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestEntityProperties(t *testing.T) {
	entity := Entity{
		ID:       "001-graphql",
		Title:    "Use GraphQL",
		Status:   DecisionAccepted,
		Date:     time.Date(2025, 11, 10, 0, 0, 0, 0, time.UTC),
		Context:  "Query layer",
		Decision: "Use GraphQL",
		Consequences: Consequences{
			Positive: []string{"Fast", "Standard"},
			Negative: []string{"Complex"},
		},
		DecisionMakers: []string{"Alice", "Bob"},
		FilePath:       "docs/decisions/001-graphql.md",
		LastModified:   time.Date(2025, 11, 10, 12, 0, 0, 0, time.UTC),
	}

	props := entity.EntityProperties()

	assert.Equal(t, "Use GraphQL", props["title"])
	assert.Equal(t, "accepted", props["status"])
	assert.Equal(t, "2025-11-10T00:00:00Z", props["date"])
	assert.Equal(t, "Query layer", props["context"])
	assert.Equal(t, "Use GraphQL", props["decision"])
	assert.Equal(t, "docs/decisions/001-graphql.md", props["file_path"])

	// Check consequences
	cons, ok := props["consequences"].(map[string]interface{})
	require.True(t, ok)
	assert.Len(t, cons["positive"], 2)
	assert.Len(t, cons["negative"], 1)

	// Check decision makers
	makers, ok := props["decision_makers"].([]string)
	require.True(t, ok)
	assert.Len(t, makers, 2)
	assert.Contains(t, makers, "Alice")
	assert.Contains(t, makers, "Bob")
}

func TestExtractSections(t *testing.T) {
	content := []byte(`# ADR 001

## Context

This is the context section.
It can have multiple lines.

## Problem Statement

This is the problem.

## Decision

This is the decision.

## Rationale

This is why we decided.

## Other Section

This should be ignored.
`)

	entity := Entity{}
	extractSections(content, &entity)

	assert.Contains(t, entity.Context, "context section")
	assert.Contains(t, entity.Context, "multiple lines")
	assert.Contains(t, entity.Problem, "problem")
	assert.Contains(t, entity.Decision, "decision")
	assert.Contains(t, entity.Rationale, "why we decided")
}

func TestStatus_IsValid(t *testing.T) {
	tests := []struct {
		status Status
		valid  bool
	}{
		{DecisionProposed, true},
		{DecisionAccepted, true},
		{DecisionRejected, true},
		{DecisionSuperseded, true},
		{DecisionDeprecated, true},
		{Status("invalid"), false},
		{Status(""), false},
	}

	for _, tt := range tests {
		t.Run(string(tt.status), func(t *testing.T) {
			assert.Equal(t, tt.valid, tt.status.IsValid())
		})
	}
}

package spec

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseSpec_WithFrontmatter(t *testing.T) {
	content := []byte(`---
title: Authentication Specification
status: active
version: 1.2.0
author: Security Team
category: security
dependencies:
  - authorization-spec
  - user-model-spec
---

# Authentication Specification

## Overview

This specification describes the authentication mechanisms.

### Related Work

See [Authorization Spec](../auth/authorization.md) for details.
Related to issue #42 and GH-123.
Discussion: /discussions/456
`)

	modTime := time.Now()
	parsed, err := ParseSpec(content, "specs/auth/authentication.md", modTime)
	require.NoError(t, err)
	require.NotNil(t, parsed)

	// Verify entity
	assert.Equal(t, "Authentication Specification", parsed.Entity.Title)
	assert.Equal(t, "active", parsed.Entity.Status)
	assert.Equal(t, "1.2.0", parsed.Entity.Version)
	assert.Equal(t, "Security Team", parsed.Entity.Author)
	assert.Equal(t, "security", parsed.Entity.Category)
	assert.Equal(t, "specs/auth/authentication.md", parsed.Entity.FilePath)
	assert.Equal(t, modTime.UnixMilli(), parsed.Entity.LastModified)
	assert.Contains(t, parsed.Entity.EntityID, "authentication")

	// Verify dependencies
	assert.Len(t, parsed.Entity.Dependencies, 2)
	assert.Contains(t, parsed.Entity.Dependencies, "authorization-spec")
	assert.Contains(t, parsed.Entity.Dependencies, "user-model-spec")

	// Verify cross-references
	assert.NotEmpty(t, parsed.CrossRefs)
	assert.Contains(t, parsed.CrossRefs[0], "authorization.md")

	// Verify issue references
	assert.Len(t, parsed.IssueRefs, 2)
	assert.Contains(t, parsed.IssueRefs, "#42")
	assert.Contains(t, parsed.IssueRefs, "GH-123")

	// Verify discussion references
	assert.Len(t, parsed.DiscussionRefs, 1)
	assert.Contains(t, parsed.DiscussionRefs[0], "/discussions/456")
}

func TestParseSpec_WithoutFrontmatter(t *testing.T) {
	content := []byte(`# API Specification

This is the API specification.

## Endpoints

See [API Endpoints](../endpoints/api-endpoints.md) for details.
`)

	modTime := time.Now()
	parsed, err := ParseSpec(content, "specs/api/README.md", modTime)
	require.NoError(t, err)
	require.NotNil(t, parsed)

	// Title extracted from H1
	assert.Equal(t, "API Specification", parsed.Entity.Title)

	// Default status
	assert.Equal(t, "active", parsed.Entity.Status)

	// Entity ID from filename
	assert.Contains(t, parsed.Entity.EntityID, "README")

	// Cross reference detected (markdown link format required)
	assert.NotEmpty(t, parsed.CrossRefs)
	assert.Contains(t, parsed.CrossRefs[0], "api-endpoints.md")
}

func TestParseSpec_StatusExtraction(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected string
	}{
		{
			name: "active status",
			content: `---
title: Test Spec
status: active
---
# Test`,
			expected: "active",
		},
		{
			name: "draft status",
			content: `---
title: Test Spec
status: draft
---
# Test`,
			expected: "draft",
		},
		{
			name: "deprecated status",
			content: `---
title: Test Spec
status: deprecated
---
# Test`,
			expected: "deprecated",
		},
		{
			name: "no status defaults to active",
			content: `---
title: Test Spec
---
# Test`,
			expected: "active",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := ParseSpec([]byte(tt.content), "specs/test.md", time.Now())
			require.NoError(t, err)
			assert.Equal(t, tt.expected, parsed.Entity.Status)
		})
	}
}

func TestParseSpec_TitleExtraction(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected string
	}{
		{
			name:     "H1 title",
			content:  "# Data Storage Specification\n\nContent",
			expected: "Data Storage Specification",
		},
		{
			name:     "no H1 uses default",
			content:  "## Subsection\n\nContent",
			expected: "Untitled Specification",
		},
		{
			name:     "frontmatter title takes precedence",
			content:  "---\ntitle: Frontmatter Title\n---\n# H1 Title\n",
			expected: "Frontmatter Title",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := ParseSpec([]byte(tt.content), "specs/test.md", time.Now())
			require.NoError(t, err)
			assert.Equal(t, tt.expected, parsed.Entity.Title)
		})
	}
}

func TestParseSpec_CrossReferences(t *testing.T) {
	content := []byte(`# Specification

References:
- Spec A: [Related Spec](../related/spec-a.md)
- Spec B: [Another Spec](./spec-b.md)
- Spec C: [Third Spec](../../other/spec-c.md)
`)

	parsed, err := ParseSpec(content, "specs/test.md", time.Now())
	require.NoError(t, err)

	// Should detect 3 cross-references
	assert.Len(t, parsed.CrossRefs, 3)
	assert.Contains(t, parsed.CrossRefs, "../related/spec-a.md")
	assert.Contains(t, parsed.CrossRefs, "./spec-b.md")
	assert.Contains(t, parsed.CrossRefs, "../../other/spec-c.md")
}

func TestParseSpec_IssueReferences(t *testing.T) {
	content := []byte(`# Specification

This spec addresses issues:
- Standard issue reference: #42
- GitHub issue reference: GH-123
- Multiple: #10, #20, GH-30

Implemented in #42 (mentioned twice should only appear once)
`)

	parsed, err := ParseSpec(content, "specs/test.md", time.Now())
	require.NoError(t, err)

	// Should detect unique issue references (no duplicates)
	assert.GreaterOrEqual(t, len(parsed.IssueRefs), 4)
	assert.Contains(t, parsed.IssueRefs, "#42")
	assert.Contains(t, parsed.IssueRefs, "#10")
	assert.Contains(t, parsed.IssueRefs, "#20")
	assert.Contains(t, parsed.IssueRefs, "GH-123")
	assert.Contains(t, parsed.IssueRefs, "GH-30")

	// Verify #42 appears only once (no duplicates)
	count42 := 0
	for _, ref := range parsed.IssueRefs {
		if ref == "#42" {
			count42++
		}
	}
	assert.Equal(t, 1, count42, "Issue #42 should appear only once")
}

func TestParseSpec_DiscussionReferences(t *testing.T) {
	content := []byte(`# Specification

Discussions:
- Main discussion: /discussions/123
- Related: /discussions/456
- Follow-up: /discussions/789

Link: https://github.com/org/repo/discussions/123
`)

	parsed, err := ParseSpec(content, "specs/test.md", time.Now())
	require.NoError(t, err)

	// Should detect unique discussion references
	assert.GreaterOrEqual(t, len(parsed.DiscussionRefs), 3)
	assert.Contains(t, parsed.DiscussionRefs, "/discussions/123")
	assert.Contains(t, parsed.DiscussionRefs, "/discussions/456")
	assert.Contains(t, parsed.DiscussionRefs, "/discussions/789")
}

func TestParseSpec_Dependencies(t *testing.T) {
	content := []byte(`---
title: Test Spec
dependencies:
  - base-spec
  - common-types
  - validation-rules
---

# Test Specification
`)

	parsed, err := ParseSpec(content, "specs/test.md", time.Now())
	require.NoError(t, err)

	// Verify dependencies
	assert.Len(t, parsed.Entity.Dependencies, 3)
	assert.Contains(t, parsed.Entity.Dependencies, "base-spec")
	assert.Contains(t, parsed.Entity.Dependencies, "common-types")
	assert.Contains(t, parsed.Entity.Dependencies, "validation-rules")
}

func TestParseSpec_InvalidFrontmatter(t *testing.T) {
	content := []byte(`---
invalid: yaml: content: [
---

# Specification
`)

	_, err := ParseSpec(content, "specs/invalid.md", time.Now())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "frontmatter")
}

func TestParseSpec_EmptyContent(t *testing.T) {
	content := []byte("")

	parsed, err := ParseSpec(content, "specs/empty.md", time.Now())
	require.NoError(t, err)
	require.NotNil(t, parsed)

	// Should still create entity with default values
	assert.Equal(t, "Untitled Specification", parsed.Entity.Title)
	assert.Equal(t, "active", parsed.Entity.Status)
	assert.Equal(t, "specs/empty.md", parsed.Entity.FilePath)
}

func TestParseSpec_VersionAndAuthor(t *testing.T) {
	content := []byte(`---
title: Versioned Spec
version: 2.3.1
author: Platform Team
---

# Versioned Specification
`)

	parsed, err := ParseSpec(content, "specs/versioned.md", time.Now())
	require.NoError(t, err)

	assert.Equal(t, "2.3.1", parsed.Entity.Version)
	assert.Equal(t, "Platform Team", parsed.Entity.Author)
}

func TestParseSpec_MultipleReferencesTypes(t *testing.T) {
	content := []byte(`# Complex Specification

This spec references:
- Other specs: [Spec A](./spec-a.md), [Spec B](../spec-b.md)
- Issues: #10, #20, GH-30, GH-40
- Discussions: /discussions/100, /discussions/200

Mixed content with [inline spec](./inline.md) and #50 and /discussions/300.
`)

	parsed, err := ParseSpec(content, "specs/complex.md", time.Now())
	require.NoError(t, err)

	// Verify all types detected
	assert.GreaterOrEqual(t, len(parsed.CrossRefs), 3)
	assert.GreaterOrEqual(t, len(parsed.IssueRefs), 5)
	assert.GreaterOrEqual(t, len(parsed.DiscussionRefs), 3)
}

func TestParseSpec_EntityIDGeneration(t *testing.T) {
	tests := []struct {
		name         string
		filePath     string
		expectedPart string
	}{
		{
			name:         "simple filename",
			filePath:     "specs/auth.md",
			expectedPart: "auth",
		},
		{
			name:         "nested path",
			filePath:     "specs/api/endpoints.md",
			expectedPart: "endpoints",
		},
		{
			name:         "readme file",
			filePath:     "specs/README.md",
			expectedPart: "README",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := []byte("# Test Spec\n\nContent")
			parsed, err := ParseSpec(content, tt.filePath, time.Now())
			require.NoError(t, err)
			assert.Contains(t, parsed.Entity.EntityID, tt.expectedPart)
		})
	}
}

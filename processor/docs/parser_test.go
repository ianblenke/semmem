package docs

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseDoc_WithFrontmatter(t *testing.T) {
	content := []byte(`---
title: System Architecture
category: architecture
---

# System Architecture

## Overview

This document describes the overall system architecture.

### References

See [Authentication Spec](../../specs/auth.md) for auth details.
Related to issue #42 and #15.

Code reference: \` + "`" + `pkg/server/server.go\` + "`" + `
`)

	modTime := time.Now()
	parsed, err := ParseDoc(content, "docs/architecture/overview.md", modTime)
	require.NoError(t, err)
	require.NotNil(t, parsed)

	// Verify entity
	assert.Equal(t, "System Architecture", parsed.Entity.Title)
	assert.Equal(t, "architecture", parsed.Entity.Category)
	assert.Equal(t, "docs/architecture/overview.md", parsed.Entity.FilePath)
	assert.Equal(t, modTime.UnixMilli(), parsed.Entity.LastModified)
	assert.Contains(t, parsed.Entity.EntityID, "architecture.overview")

	// Verify references
	assert.NotEmpty(t, parsed.SpecRefs)
	assert.Contains(t, parsed.SpecRefs[0], "specs/auth.md")

	assert.Len(t, parsed.IssueRefs, 2)
	assert.Contains(t, parsed.IssueRefs, "#42")
	assert.Contains(t, parsed.IssueRefs, "#15")

	assert.NotEmpty(t, parsed.CodeRefs)
	assert.Contains(t, parsed.CodeRefs[0], "pkg/server/server.go")
}

func TestParseDoc_WithoutFrontmatter(t *testing.T) {
	content := []byte(`# API Documentation

This is the API documentation.

## Endpoints

See docs/specs/api-spec.md for details.
`)

	modTime := time.Now()
	parsed, err := ParseDoc(content, "docs/api/README.md", modTime)
	require.NoError(t, err)
	require.NotNil(t, parsed)

	// Title extracted from H1
	assert.Equal(t, "API Documentation", parsed.Entity.Title)
	assert.Equal(t, "api", parsed.Entity.Category)
	assert.Contains(t, parsed.Entity.EntityID, "api.README")

	// Spec reference detected
	assert.NotEmpty(t, parsed.SpecRefs)
}

func TestParseDoc_CategoryExtraction(t *testing.T) {
	tests := []struct {
		name     string
		filePath string
		expected string
	}{
		{
			name:     "architecture docs",
			filePath: "docs/architecture/design.md",
			expected: "architecture",
		},
		{
			name:     "api docs",
			filePath: "docs/api/endpoints.md",
			expected: "api",
		},
		{
			name:     "root docs",
			filePath: "docs/README.md",
			expected: "general", // Parser defaults to "general" for root docs
		},
		{
			name:     "nested docs",
			filePath: "docs/guides/getting-started/setup.md",
			expected: "guides",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := []byte("# Test Doc\n\nContent")
			parsed, err := ParseDoc(content, tt.filePath, time.Now())
			require.NoError(t, err)
			assert.Equal(t, tt.expected, parsed.Entity.Category)
		})
	}
}

func TestParseDoc_TitleExtraction(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		expected string
	}{
		{
			name:     "H1 title",
			content:  "# My Document Title\n\nContent",
			expected: "My Document Title",
		},
		{
			name:     "no H1 uses filename",
			content:  "## Subsection\n\nContent",
			expected: "Overview", // from filepath (capitalized)
		},
		{
			name:     "frontmatter title takes precedence",
			content:  "---\ntitle: Frontmatter Title\n---\n# H1 Title\n",
			expected: "Frontmatter Title",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := ParseDoc([]byte(tt.content), "docs/overview.md", time.Now())
			require.NoError(t, err)
			assert.Equal(t, tt.expected, parsed.Entity.Title)
		})
	}
}

func TestParseDoc_MultipleReferences(t *testing.T) {
	content := []byte(`# Documentation

References:
- Spec: docs/specs/auth.md
- Spec: docs/specs/storage.md
- Issue: #10, #20, #30
- Code: \` + "`" + `pkg/main.go\` + "`" + `, \` + "`" + `pkg/server.go\` + "`" + `
`)

	parsed, err := ParseDoc(content, "docs/test.md", time.Now())
	require.NoError(t, err)

	// Multiple spec references
	assert.Len(t, parsed.SpecRefs, 2)

	// Multiple issue references
	assert.Len(t, parsed.IssueRefs, 3)

	// Multiple code references
	assert.Len(t, parsed.CodeRefs, 2)
}

func TestParseDoc_InvalidFrontmatter(t *testing.T) {
	content := []byte(`---
invalid: yaml: content: [
---

# Document
`)

	_, err := ParseDoc(content, "docs/invalid.md", time.Now())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "frontmatter")
}

func TestParseDoc_EmptyContent(t *testing.T) {
	content := []byte("")

	parsed, err := ParseDoc(content, "docs/empty.md", time.Now())
	require.NoError(t, err)
	require.NotNil(t, parsed)

	// Should still create entity with default values
	assert.Equal(t, "Empty", parsed.Entity.Title) // from filename (capitalized)
	assert.Equal(t, "docs/empty.md", parsed.Entity.FilePath)
}

package entity

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewEntityID(t *testing.T) {
	tests := []struct {
		name     string
		domain   string
		category string
		instance string
		expected string
	}{
		{
			name:     "spec with category",
			domain:   "docs",
			category: "specs",
			instance: "auth-spec",
			expected: "org.semmem.docs.specs.auth-spec",
		},
		{
			name:     "doc without category",
			domain:   "docs",
			category: "",
			instance: "getting-started",
			expected: "org.semmem.docs.getting-started",
		},
		{
			name:     "github issue",
			domain:   "github",
			category: "issues",
			instance: "42",
			expected: "org.semmem.github.issues.42",
		},
		{
			name:     "code element",
			domain:   "code",
			category: "natsclient",
			instance: "Client",
			expected: "org.semmem.code.natsclient.Client",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := NewEntityID(tt.domain, tt.category, tt.instance)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestParseEntityID(t *testing.T) {
	tests := []struct {
		name             string
		entityID         string
		expectedDomain   string
		expectedCategory string
		expectedInstance string
		expectError      bool
	}{
		{
			name:             "valid spec ID",
			entityID:         "org.semmem.docs.specs.auth-spec",
			expectedDomain:   "docs",
			expectedCategory: "specs",
			expectedInstance: "auth-spec",
			expectError:      false,
		},
		{
			name:             "valid doc ID without category",
			entityID:         "org.semmem.docs.getting-started",
			expectedDomain:   "docs",
			expectedCategory: "",
			expectedInstance: "getting-started",
			expectError:      false,
		},
		{
			name:             "valid code ID with nested instance",
			entityID:         "org.semmem.code.natsclient.test.Helper",
			expectedDomain:   "code",
			expectedCategory: "natsclient",
			expectedInstance: "test.Helper",
			expectError:      false,
		},
		{
			name:        "invalid - too few parts",
			entityID:    "org.semmem.docs",
			expectError: true,
		},
		{
			name:        "invalid - wrong prefix",
			entityID:    "com.example.docs.specs.auth",
			expectError: true,
		},
		{
			name:        "invalid - missing org",
			entityID:    "semmem.docs.specs.auth",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			domain, category, instance, err := ParseEntityID(tt.entityID)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expectedDomain, domain)
				assert.Equal(t, tt.expectedCategory, category)
				assert.Equal(t, tt.expectedInstance, instance)
			}
		})
	}
}

func TestValidateEntityID(t *testing.T) {
	tests := []struct {
		name     string
		entityID string
		valid    bool
	}{
		{
			name:     "valid spec ID",
			entityID: "org.semmem.docs.specs.auth-spec",
			valid:    true,
		},
		{
			name:     "valid doc ID",
			entityID: "org.semmem.docs.getting-started",
			valid:    true,
		},
		{
			name:     "invalid - too short",
			entityID: "org.semmem.docs",
			valid:    false,
		},
		{
			name:     "invalid - wrong prefix",
			entityID: "com.example.docs.specs.auth",
			valid:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateEntityID(tt.entityID)
			if tt.valid {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}

func TestSpecEntity_Serialization(t *testing.T) {
	spec := &SpecEntity{
		EntityID:     "org.semmem.docs.specs.auth-spec",
		Type:         "Spec",
		Title:        "Authentication Specification",
		Status:       "active",
		Version:      "1.0.0",
		Author:       "test@example.com",
		LastModified: 1699564800000,
		ContentRef:   "content-hash-123",
		FilePath:     "specs/auth.md",
		Category:     "authentication",
		Dependencies: []string{"org.semmem.docs.specs.user-spec"},
		Hash:         "sha256:abc123",
	}

	// Marshal to JSON
	data, err := json.Marshal(spec)
	require.NoError(t, err)

	// Unmarshal back
	var decoded SpecEntity
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	// Verify
	assert.Equal(t, spec.EntityID, decoded.EntityID)
	assert.Equal(t, spec.Title, decoded.Title)
	assert.Equal(t, spec.Status, decoded.Status)
	assert.Equal(t, spec.Version, decoded.Version)
	assert.Equal(t, spec.Dependencies, decoded.Dependencies)
}

func TestDocEntity_Serialization(t *testing.T) {
	doc := &DocEntity{
		EntityID:     "org.semmem.docs.getting-started",
		Type:         "Doc",
		Title:        "Getting Started Guide",
		FilePath:     "docs/getting-started.md",
		LastModified: 1699564800000,
		ContentRef:   "content-hash-456",
		Category:     "guides",
		Hash:         "sha256:def456",
	}

	// Marshal to JSON
	data, err := json.Marshal(doc)
	require.NoError(t, err)

	// Unmarshal back
	var decoded DocEntity
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	// Verify
	assert.Equal(t, doc.EntityID, decoded.EntityID)
	assert.Equal(t, doc.Title, decoded.Title)
	assert.Equal(t, doc.FilePath, decoded.FilePath)
	assert.Equal(t, doc.Category, decoded.Category)
}

func TestSpecEntity_ToEntityState(t *testing.T) {
	spec := &SpecEntity{
		EntityID:     "org.semmem.docs.specs.auth-spec",
		Type:         "Spec",
		Title:        "Auth Spec",
		Status:       "active",
		LastModified: 1699564800000,
		ContentRef:   "content-hash",
		FilePath:     "specs/auth.md",
	}

	state := spec.ToEntityState()

	require.NotNil(t, state)
	assert.Equal(t, "org.semmem.docs.specs.auth-spec", state.Node.ID)
	assert.Equal(t, "Spec", state.Node.Type)
	assert.NotEmpty(t, state.Node.Properties)
	assert.Equal(t, "content-hash", state.ObjectRef)
	assert.Equal(t, "semmem.entity.spec.v1", state.MessageType)

	// Verify properties contain entity data
	assert.Equal(t, "Auth Spec", state.Node.Properties["title"])
	assert.Equal(t, "active", state.Node.Properties["status"])
}

func TestDocEntity_ToEntityState(t *testing.T) {
	doc := &DocEntity{
		EntityID:     "org.semmem.docs.guide",
		Type:         "Doc",
		Title:        "Guide",
		FilePath:     "docs/guide.md",
		LastModified: 1699564800000,
		ContentRef:   "content-hash",
	}

	state := doc.ToEntityState()

	require.NotNil(t, state)
	assert.Equal(t, "org.semmem.docs.guide", state.Node.ID)
	assert.Equal(t, "Doc", state.Node.Type)
	assert.NotEmpty(t, state.Node.Properties)
	assert.Equal(t, "content-hash", state.ObjectRef)
	assert.Equal(t, "semmem.entity.doc.v1", state.MessageType)
}

func TestEntityTypes(t *testing.T) {
	// Verify all entity type constants are defined
	types := []Type{
		TypeSpec,
		TypeDoc,
		TypeIssue,
		TypeDiscussion,
		TypePR,
		TypeCode,
		TypeDecision,
	}

	for _, typ := range types {
		assert.NotEmpty(t, string(typ), "Entity type should not be empty")
	}

	// Verify type uniqueness
	seen := make(map[Type]bool)
	for _, typ := range types {
		assert.False(t, seen[typ], "Entity type %s should be unique", typ)
		seen[typ] = true
	}
}

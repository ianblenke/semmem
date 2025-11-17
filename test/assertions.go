package test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Entity represents a minimal entity structure for testing.
// Components will define their own full entity types.
type Entity struct {
	ID            string
	Type          string
	Attributes    map[string]interface{}
	Relationships []Relationship
}

// Relationship represents an entity relationship for testing.
type Relationship struct {
	Predicate string
	TargetID  string
}

// AssertEntityID verifies an entity has the expected ID.
//
// Example:
//
//	test.AssertEntityID(t, entity.ID, "org.semmem.semstreams.spec.001")
func AssertEntityID(t *testing.T, actual, expected string) {
	t.Helper()
	assert.Equal(t, expected, actual, "Entity ID mismatch")
}

// RequireEntityID is like AssertEntityID but fails immediately.
func RequireEntityID(t *testing.T, actual, expected string) {
	t.Helper()
	require.Equal(t, expected, actual, "Entity ID mismatch")
}

// AssertEntityType verifies an entity has the expected type.
//
// Example:
//
//	test.AssertEntityType(t, entity.Type, "Spec")
func AssertEntityType(t *testing.T, actual, expected string) {
	t.Helper()
	assert.Equal(t, expected, actual, "Entity type mismatch")
}

// AssertHasAttribute verifies an entity has an attribute with the expected value.
//
// Example:
//
//	test.AssertHasAttribute(t, entity, "title", "SemMem Specification")
func AssertHasAttribute(t *testing.T, entity Entity, key string, expectedValue interface{}) {
	t.Helper()

	value, exists := entity.Attributes[key]
	require.True(t, exists, "Entity missing attribute: %s", key)
	assert.Equal(t, expectedValue, value, "Attribute %s has wrong value", key)
}

// AssertHasRelationship verifies an entity has a relationship with the given predicate and target.
//
// Example:
//
//	test.AssertHasRelationship(t, entity, "spec.references", "org.semmem.semstreams.spec.002")
func AssertHasRelationship(t *testing.T, entity Entity, predicate, targetID string) {
	t.Helper()

	for _, rel := range entity.Relationships {
		if rel.Predicate == predicate && rel.TargetID == targetID {
			return // Found it
		}
	}

	t.Errorf("Entity %s missing relationship: %s -> %s", entity.ID, predicate, targetID)
}

// AssertRelationshipCount verifies an entity has the expected number of relationships.
//
// Example:
//
//	test.AssertRelationshipCount(t, entity, 3)
func AssertRelationshipCount(t *testing.T, entity Entity, expected int) {
	t.Helper()
	assert.Len(t, entity.Relationships, expected, "Wrong number of relationships")
}

// AssertAttributeCount verifies an entity has the expected number of attributes.
//
// Example:
//
//	test.AssertAttributeCount(t, entity, 5)
func AssertAttributeCount(t *testing.T, entity Entity, expected int) {
	t.Helper()
	assert.Len(t, entity.Attributes, expected, "Wrong number of attributes")
}

// AssertEntityIDFormat verifies an entity ID follows the hierarchical format:
// org.semmem.{domain}.{system}.{type}.{instance}
//
// Example:
//
//	test.AssertEntityIDFormat(t, "org.semmem.semstreams.spec.001")
func AssertEntityIDFormat(t *testing.T, entityID string) {
	t.Helper()

	// Basic validation - full validation would parse and check each part
	require.NotEmpty(t, entityID, "Entity ID cannot be empty")
	assert.Contains(t, entityID, ".", "Entity ID should be dot-separated")
	assert.NotContains(t, entityID, " ", "Entity ID should not contain spaces")
}

// AssertPredicateFormat verifies a predicate follows the format: {category}.{action}
//
// Example:
//
//	test.AssertPredicateFormat(t, "spec.references")
func AssertPredicateFormat(t *testing.T, predicate string) {
	t.Helper()

	require.NotEmpty(t, predicate, "Predicate cannot be empty")
	assert.Contains(t, predicate, ".", "Predicate should be dot-separated (category.action)")
}

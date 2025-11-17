package test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGetSharedNATSClient verifies the test infrastructure is working.
func TestGetSharedNATSClient(t *testing.T) {
	// This test demonstrates how to use the NATS test infrastructure
	tc := GetSharedNATSClient(t)

	// Verify client is ready
	assert.True(t, tc.IsReady(), "NATS client should be ready")
	assert.NotEmpty(t, tc.URL, "NATS URL should be set")

	// Verify we can create a KV bucket
	ctx := context.Background()
	bucket, err := tc.CreateKVBucket(ctx, "test_example_bucket")
	require.NoError(t, err, "Should be able to create KV bucket")
	require.NotNil(t, bucket, "Bucket should not be nil")

	// Verify we can put/get values
	_, err = bucket.Put(ctx, "test_key", []byte("test_value"))
	require.NoError(t, err, "Should be able to put value")

	entry, err := bucket.Get(ctx, "test_key")
	require.NoError(t, err, "Should be able to get value")
	assert.Equal(t, []byte("test_value"), entry.Value(), "Value should match")
}

// TestCreateTestBuckets verifies the standard bucket creation helper.
func TestCreateTestBuckets(t *testing.T) {
	tc := GetSharedNATSClient(t)

	// Create standard SemMem buckets with test prefix
	buckets := CreateTestBuckets(t, tc, "test_semmem")

	// Verify all expected buckets were created
	expectedBuckets := []string{
		"ENTITY_STATES",
		"PREDICATE_INDEX",
		"INCOMING_INDEX",
		"ALIAS_INDEX",
		"SPATIAL_INDEX",
		"TEMPORAL_INDEX",
	}

	for _, name := range expectedBuckets {
		bucket, exists := buckets[name]
		assert.True(t, exists, "Bucket %s should exist", name)
		assert.NotNil(t, bucket, "Bucket %s should not be nil", name)
	}
}

// TestEntityAssertions demonstrates the entity assertion helpers.
func TestEntityAssertions(t *testing.T) {
	// Create a test entity
	entity := Entity{
		ID:   "org.semmem.semstreams.spec.001",
		Type: "Spec",
		Attributes: map[string]interface{}{
			"title":  "Test Spec",
			"author": "Test Author",
			"status": "draft",
		},
		Relationships: []Relationship{
			{Predicate: "spec.references", TargetID: "org.semmem.semstreams.spec.002"},
			{Predicate: "spec.implements", TargetID: "org.semmem.semstreams.req.001"},
		},
	}

	// Test assertions
	AssertEntityID(t, entity.ID, "org.semmem.semstreams.spec.001")
	AssertEntityType(t, entity.Type, "Spec")
	AssertEntityIDFormat(t, entity.ID)

	AssertHasAttribute(t, entity, "title", "Test Spec")
	AssertHasAttribute(t, entity, "author", "Test Author")
	AssertAttributeCount(t, entity, 3)

	AssertHasRelationship(t, entity, "spec.references", "org.semmem.semstreams.spec.002")
	AssertRelationshipCount(t, entity, 2)
	AssertPredicateFormat(t, "spec.references")
}

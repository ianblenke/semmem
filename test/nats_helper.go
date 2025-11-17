package test

import (
	"context"
	"testing"

	"github.com/c360/semstreams/natsclient"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/stretchr/testify/require"
)

// GetSharedNATSClient returns a NATS test client for integration tests.
// Leverages semstreams/natsclient.NewTestClient which handles testcontainer lifecycle.
//
// The client includes JetStream and KV store enabled.
//
// Example:
//
//	func TestSomething(t *testing.T) {
//	    if testing.Short() {
//	        t.Skip("Skipping integration test in short mode")
//	    }
//
//	    tc := test.GetSharedNATSClient(t)
//
//	    // Create KV bucket for test (uses tc.CreateKVBucket from semstreams)
//	    bucket, err := tc.CreateKVBucket(context.Background(), "TEST_BUCKET")
//	    require.NoError(t, err)
//
//	    // Use bucket...
//	}
func GetSharedNATSClient(t *testing.T) *natsclient.TestClient {
	t.Helper()

	// Skip in short mode
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Use semstreams NewTestClient - it handles cleanup via t.Cleanup()
	return natsclient.NewTestClient(t,
		natsclient.WithJetStream(),
		natsclient.WithKV(),
	)
}

// CreateTestBuckets creates standard KV buckets used across SemMem tests.
// These are the buckets required by SemStreams GraphProcessor.
//
// Example:
//
//	tc := test.GetSharedNATSClient(t)
//	buckets := test.CreateTestBuckets(t, tc, "test")
//	// buckets["ENTITY_STATES"], buckets["PREDICATE_INDEX"], etc.
func CreateTestBuckets(t *testing.T, tc *natsclient.TestClient, prefix string) map[string]jetstream.KeyValue {
	t.Helper()

	ctx := context.Background()
	buckets := make(map[string]jetstream.KeyValue)

	// Standard bucket names for GraphProcessor
	bucketNames := []string{
		"ENTITY_STATES",
		"PREDICATE_INDEX",
		"INCOMING_INDEX",
		"ALIAS_INDEX",
		"SPATIAL_INDEX",
		"TEMPORAL_INDEX",
	}

	// Create each bucket with test prefix
	for _, name := range bucketNames {
		bucketName := prefix + "_" + name
		bucket, err := tc.CreateKVBucket(ctx, bucketName)
		require.NoError(t, err, "Failed to create bucket: %s", bucketName)
		buckets[name] = bucket
	}

	return buckets
}

package task

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/nats-io/nats.go"
)

// MappingStore provides persistent storage for task→issue mappings
//
// Mappings are stored in NATS KV with key format:
//
//	task:{spec-id}:{task-hash}
//
// This allows:
//   - Idempotency: Don't recreate issues for same task
//   - Lookup: Find issue number given task hash
//   - Cleanup: Delete mappings when tasks removed
type MappingStore interface {
	// Put stores a task→issue mapping
	Put(ctx context.Context, mapping *Mapping) error

	// Get retrieves a mapping by task hash
	// Returns nil if mapping doesn't exist (not an error)
	Get(ctx context.Context, taskHash string) (*Mapping, error)

	// Delete removes a mapping
	Delete(ctx context.Context, taskHash string) error

	// ListBySpec lists all mappings for a spec
	ListBySpec(ctx context.Context, specID string) ([]*Mapping, error)
}

// natsKVStore implements MappingStore using NATS KV
type natsKVStore struct {
	kv nats.KeyValue
}

// NewNATSKVStore creates a mapping store backed by NATS KV
func NewNATSKVStore(ctx context.Context, js nats.JetStreamContext, bucketName string) (MappingStore, error) {
	// Check context before starting
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	// Create or get existing KV bucket
	// TODO: Upgrade to context-aware NATS client when available
	kv, err := js.KeyValue(bucketName)
	if err != nil {
		// Bucket doesn't exist, create it
		kv, err = js.CreateKeyValue(&nats.KeyValueConfig{
			Bucket:      bucketName,
			Description: "Task to GitHub issue mappings",
			TTL:         0, // No expiration
			History:     5, // Keep last 5 versions
		})
		if err != nil {
			return nil, fmt.Errorf("failed to create KV bucket: %w", err)
		}
	}

	return &natsKVStore{kv: kv}, nil
}

// Put stores a task→issue mapping
func (s *natsKVStore) Put(ctx context.Context, mapping *Mapping) error {
	// Check context before operation
	if ctx.Err() != nil {
		return ctx.Err()
	}

	key := buildKey(mapping.SpecID, mapping.TaskHash)

	data, err := json.Marshal(mapping)
	if err != nil {
		return fmt.Errorf("failed to marshal mapping: %w", err)
	}

	_, err = s.kv.Put(key, data)
	if err != nil {
		return fmt.Errorf("failed to store mapping: %w", err)
	}

	return nil
}

// Get retrieves a mapping by task hash
func (s *natsKVStore) Get(ctx context.Context, taskHash string) (*Mapping, error) {
	// Check context before operation
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	// Note: We need spec ID to build the key, but for lookup we might not have it
	// For now, we'll scan all keys (inefficient but works for MVP)
	// TODO: Consider using secondary index or scanning by prefix

	keys, err := s.kv.Keys()
	if err != nil {
		// If no keys exist, that's not an error - just no mappings yet
		if err == nats.ErrNoKeysFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to list keys: %w", err)
	}

	for _, key := range keys {
		entry, err := s.kv.Get(key)
		if err != nil {
			continue
		}

		var mapping Mapping
		if err := json.Unmarshal(entry.Value(), &mapping); err != nil {
			continue
		}

		if mapping.TaskHash == taskHash {
			return &mapping, nil
		}
	}

	return nil, nil // Not found (not an error)
}

// Delete removes a mapping
func (s *natsKVStore) Delete(ctx context.Context, taskHash string) error {
	// Find the key first
	mapping, err := s.Get(ctx, taskHash)
	if err != nil {
		return err
	}
	if mapping == nil {
		return nil // Already deleted
	}

	key := buildKey(mapping.SpecID, mapping.TaskHash)
	return s.kv.Delete(key)
}

// ListBySpec lists all mappings for a spec
func (s *natsKVStore) ListBySpec(ctx context.Context, specID string) ([]*Mapping, error) {
	// Check context before operation
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	prefix := "task." + specID + "."

	keys, err := s.kv.Keys()
	if err != nil {
		// If no keys exist, return empty list
		if err == nats.ErrNoKeysFound {
			return []*Mapping{}, nil
		}
		return nil, fmt.Errorf("failed to list keys: %w", err)
	}

	var mappings []*Mapping
	for _, key := range keys {
		// Filter by prefix
		if len(key) < len(prefix) || key[:len(prefix)] != prefix {
			continue
		}

		entry, err := s.kv.Get(key)
		if err != nil {
			continue
		}

		var mapping Mapping
		if err := json.Unmarshal(entry.Value(), &mapping); err != nil {
			continue
		}

		mappings = append(mappings, &mapping)
	}

	return mappings, nil
}

// buildKey creates a NATS KV key from spec ID and task hash
// Uses dots instead of colons since NATS KV keys have restrictions
func buildKey(specID, taskHash string) string {
	return fmt.Sprintf("task.%s.%s", specID, taskHash)
}

// MockMappingStore is an in-memory implementation for testing
type MockMappingStore struct {
	mappings map[string]*Mapping
}

// NewMockMappingStore creates an in-memory mapping store
func NewMockMappingStore() *MockMappingStore {
	return &MockMappingStore{
		mappings: make(map[string]*Mapping),
	}
}

// Put stores a task mapping in the mock store for testing.
func (m *MockMappingStore) Put(ctx context.Context, mapping *Mapping) error {
	_ = ctx // Mock - synchronous in-memory operation
	m.mappings[mapping.TaskHash] = mapping
	return nil
}

// Get retrieves a task mapping by hash from the mock store, returning nil if not found.
func (m *MockMappingStore) Get(ctx context.Context, taskHash string) (*Mapping, error) {
	_ = ctx // Mock - synchronous in-memory operation
	mapping, exists := m.mappings[taskHash]
	if !exists {
		return nil, nil
	}
	return mapping, nil
}

// Delete removes a task mapping from the mock store by hash.
func (m *MockMappingStore) Delete(ctx context.Context, taskHash string) error {
	_ = ctx // Mock - synchronous in-memory operation
	delete(m.mappings, taskHash)
	return nil
}

// ListBySpec returns all task mappings associated with a specific spec ID from the mock store.
func (m *MockMappingStore) ListBySpec(ctx context.Context, specID string) ([]*Mapping, error) {
	_ = ctx // Mock - synchronous in-memory operation
	var result []*Mapping
	for _, mapping := range m.mappings {
		if mapping.SpecID == specID {
			result = append(result, mapping)
		}
	}
	return result, nil
}

// Reset clears all mappings (for tests)
func (m *MockMappingStore) Reset() {
	m.mappings = make(map[string]*Mapping)
}

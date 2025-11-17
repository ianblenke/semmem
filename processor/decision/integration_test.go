// Package decision provides integration tests for the Processor component.
// Tests verify end-to-end behavior including file watching, parsing, entity creation,
// and graph event publishing for architectural decision records (ADRs).
package decision

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/c360/semmem/input/filewatcher"
	"github.com/c360/semmem/test"
	"github.com/c360/semstreams/graph"
	"github.com/c360/semstreams/natsclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupTest creates NATS client and temporary directory for test files
func setupTest(t *testing.T) (*natsclient.Client, string) {
	t.Helper()
	tc := test.GetSharedNATSClient(t)

	// Create temporary directory for test files
	tmpDir, err := os.MkdirTemp("", "decision-integration-test-*")
	require.NoError(t, err)

	t.Cleanup(func() {
		os.RemoveAll(tmpDir)
	})

	return tc.Client, tmpDir
}

// TestDecisionIntegration_ADRParsing tests full ADR parsing workflow
func TestDecisionIntegration_ADRParsing(t *testing.T) {
	natsClient, tmpDir := setupTest(t)

	// Configure Processor
	config := Config{
		InputSubject:     "docs.file.changed",
		OutputSubject:    "entity.decisions",
		DecisionPrefix:   "decision",
		DetectSpecRefs:   true,
		DetectSupersedes: true,
	}

	deps := ComponentDependencies{
		NATSClient: natsClient,
		Logger:     slog.Default(),
	}

	processor, err := NewProcessor(config, deps)
	require.NoError(t, err)
	require.NotNil(t, processor)

	err = processor.Initialize()
	require.NoError(t, err)

	// Subscribe to output events
	nc := natsClient.GetConnection()
	sub, err := nc.SubscribeSync(config.OutputSubject)
	require.NoError(t, err)
	defer sub.Unsubscribe()

	// Start processor
	ctx := context.Background()
	go func() {
		_ = processor.Start(ctx)
	}()
	time.Sleep(100 * time.Millisecond)

	// Create ADR file
	adrDir := filepath.Join(tmpDir, "decisions")
	err = os.MkdirAll(adrDir, 0755)
	require.NoError(t, err)

	adrContent := []byte(`---
title: Use GraphQL for Query Interface
status: accepted
date: 2025-11-10
decision_makers:
  - Alice
  - Bob
consulted:
  - Charlie
informed:
  - Team
---

# Use GraphQL for Query Interface

## Context
We need a flexible query interface for AI agents to access the semantic graph.

## Problem
REST APIs are verbose and require multiple round trips for complex queries.

## Decision
We will use GraphQL as the primary query interface for SemMem.

## Rationale
- Token-efficient queries reduce context usage
- Standard protocol with good tooling
- Supports complex relationships

## Consequences

### Positive
- Token-efficient queries
- Standard protocol
- Good Go support

### Negative
- Server complexity
- Query depth limits

### Neutral
- Learning curve
`)

	adrPath := filepath.Join(adrDir, "001-graphql.md")
	err = os.WriteFile(adrPath, adrContent, 0644)
	require.NoError(t, err)

	// Create file event
	fileInfo, err := os.Stat(adrPath)
	require.NoError(t, err)

	fileEvent := &filewatcher.FileEvent{
		Path:      adrPath,
		Operation: "created",
		ModTime:   fileInfo.ModTime().UnixMilli(),
	}

	fileEventJSON, err := json.Marshal(fileEvent)
	require.NoError(t, err)

	// Publish file event
	err = nc.Publish(config.InputSubject, fileEventJSON)
	require.NoError(t, err)

	// Wait for entity event
	receivedEvent, err := sub.NextMsg(3 * time.Second)
	require.NoError(t, err, "Should receive entity event within timeout")
	require.NotNil(t, receivedEvent)

	// Parse entity state
	var entityState graph.EntityState
	err = json.Unmarshal(receivedEvent.Data, &entityState)
	require.NoError(t, err)

	// Verify entity type
	assert.Equal(t, "org.semmem.decision", entityState.Node.Type)

	// Verify entity properties
	props := entityState.Node.Properties
	assert.Equal(t, "Use GraphQL for Query Interface", props["title"])
	assert.Equal(t, "accepted", props["status"])
	assert.Contains(t, props["decision"], "GraphQL")
	assert.Contains(t, props["rationale"], "Token-efficient")

	// Verify decision makers
	decisionMakers, ok := props["decision_makers"].([]interface{})
	require.True(t, ok, "decision_makers should be array")
	assert.Len(t, decisionMakers, 2)

	// Verify consequences
	consequences, ok := props["consequences"].(map[string]interface{})
	require.True(t, ok, "consequences should be map")

	positive, ok := consequences["positive"].([]interface{})
	require.True(t, ok)
	assert.Len(t, positive, 3)

	negative, ok := consequences["negative"].([]interface{})
	require.True(t, ok)
	assert.Len(t, negative, 2)

	// Stop processor
	err = processor.Stop(5 * time.Second)
	require.NoError(t, err)
}

// TestDecisionIntegration_DecisionEvolution tests supersedes relationships
func TestDecisionIntegration_DecisionEvolution(t *testing.T) {
	natsClient, tmpDir := setupTest(t)

	config := Config{
		InputSubject:     "docs.file.changed",
		OutputSubject:    "entity.decisions",
		DecisionPrefix:   "decision",
		DetectSupersedes: true,
	}

	deps := ComponentDependencies{
		NATSClient: natsClient,
		Logger:     slog.Default(),
	}

	processor, err := NewProcessor(config, deps)
	require.NoError(t, err)

	err = processor.Initialize()
	require.NoError(t, err)

	// Subscribe to output
	nc := natsClient.GetConnection()
	sub, err := nc.SubscribeSync(config.OutputSubject)
	require.NoError(t, err)
	defer sub.Unsubscribe()

	// Ensure subscription is active
	err = nc.Flush()
	require.NoError(t, err)

	ctx := context.Background()
	go func() {
		_ = processor.Start(ctx)
	}()
	time.Sleep(200 * time.Millisecond)

	// Create ADR directory
	adrDir := filepath.Join(tmpDir, "decisions")
	err = os.MkdirAll(adrDir, 0755)
	require.NoError(t, err)

	// Create ADR-001 (original)
	adr001 := []byte(`---
title: Use REST for API
status: superseded
date: 2025-01-01
---

# Use REST for API

## Decision
Use REST APIs for all external interfaces.

## Rationale
REST is widely understood and well-supported.
`)

	err = os.WriteFile(filepath.Join(adrDir, "001-rest.md"), adr001, 0644)
	require.NoError(t, err)

	// Create ADR-002 (supersedes ADR-001)
	adr002 := []byte(`---
title: Use GraphQL instead of REST
status: accepted
date: 2025-11-10
---

# Use GraphQL instead of REST

**Supersedes**: ADR-001

## Decision
Use GraphQL for our query interface, replacing the REST API.

## Rationale
- More flexible than REST
- Reduces over-fetching
- Better for AI agents

## Context
After using REST for 6 months, we found it too verbose for AI agents.
`)

	err = os.WriteFile(filepath.Join(adrDir, "002-graphql.md"), adr002, 0644)
	require.NoError(t, err)

	// Process ADR-002
	fileInfo, err := os.Stat(filepath.Join(adrDir, "002-graphql.md"))
	require.NoError(t, err)

	fileEvent := &filewatcher.FileEvent{
		Path:      filepath.Join(adrDir, "002-graphql.md"),
		Operation: "created",
		ModTime:   fileInfo.ModTime().UnixMilli(),
	}

	eventJSON, err := json.Marshal(fileEvent)
	require.NoError(t, err)

	err = nc.Publish(config.InputSubject, eventJSON)
	require.NoError(t, err)

	// Wait for entity
	msg, err := sub.NextMsg(3 * time.Second)
	require.NoError(t, err, "Should receive entity event")

	var entityState graph.EntityState
	err = json.Unmarshal(msg.Data, &entityState)
	require.NoError(t, err)

	// Verify supersedes edge exists
	foundSupersedes := false
	for _, edge := range entityState.Edges {
		if edge.EdgeType == "supersedes" {
			assert.Contains(t, edge.ToEntityID, "001")
			foundSupersedes = true
			break
		}
	}
	assert.True(t, foundSupersedes, "Should have supersedes edge to ADR-001")

	// Stop processor
	err = processor.Stop(5 * time.Second)
	require.NoError(t, err)
}

// TestDecisionIntegration_ImpactLinking tests decision → spec relationships
func TestDecisionIntegration_ImpactLinking(t *testing.T) {
	natsClient, tmpDir := setupTest(t)

	config := Config{
		InputSubject:   "docs.file.changed",
		OutputSubject:  "entity.decisions",
		DecisionPrefix: "decision",
		DetectSpecRefs: true,
	}

	deps := ComponentDependencies{
		NATSClient: natsClient,
		Logger:     slog.Default(),
	}

	processor, err := NewProcessor(config, deps)
	require.NoError(t, err)

	err = processor.Initialize()
	require.NoError(t, err)

	// Subscribe to output
	nc := natsClient.GetConnection()
	sub, err := nc.SubscribeSync(config.OutputSubject)
	require.NoError(t, err)
	defer sub.Unsubscribe()

	// Ensure subscription is active
	err = nc.Flush()
	require.NoError(t, err)

	ctx := context.Background()
	go func() {
		_ = processor.Start(ctx)
	}()
	time.Sleep(200 * time.Millisecond)

	// Create ADR with spec references
	adrDir := filepath.Join(tmpDir, "decisions")
	err = os.MkdirAll(adrDir, 0755)
	require.NoError(t, err)

	adrContent := []byte(`---
title: Adopt Event-Driven Architecture
status: accepted
date: 2025-11-10
---

# Adopt Event-Driven Architecture

## Decision
All components will communicate via NATS messaging.

## Impacts
- [Component Architecture](specs/architecture/components.md)
- [Messaging Spec](specs/infrastructure/messaging.md)

## Rationale
Event-driven architecture provides better decoupling and scalability.
`)

	adrPath := filepath.Join(adrDir, "003-events.md")
	err = os.WriteFile(adrPath, adrContent, 0644)
	require.NoError(t, err)

	// Process file
	fileInfo, err := os.Stat(adrPath)
	require.NoError(t, err)

	fileEvent := &filewatcher.FileEvent{
		Path:      adrPath,
		Operation: "created",
		ModTime:   fileInfo.ModTime().UnixMilli(),
	}

	eventJSON, err := json.Marshal(fileEvent)
	require.NoError(t, err)

	err = nc.Publish(config.InputSubject, eventJSON)
	require.NoError(t, err)

	// Wait for entity
	msg, err := sub.NextMsg(3 * time.Second)
	require.NoError(t, err, "Should receive entity event")

	var entityState graph.EntityState
	err = json.Unmarshal(msg.Data, &entityState)
	require.NoError(t, err)

	// Verify impact edges
	impactCount := 0
	for _, edge := range entityState.Edges {
		if edge.EdgeType == "affects" {
			impactCount++
			assert.Contains(t, edge.ToEntityID, "spec")
		}
	}
	assert.Equal(t, 2, impactCount, "Should have 2 impact edges")

	// Stop processor
	err = processor.Stop(5 * time.Second)
	require.NoError(t, err)
}

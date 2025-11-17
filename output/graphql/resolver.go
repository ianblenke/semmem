package graphql

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/c360/semstreams/errors"
	"github.com/c360/semstreams/graph"
	graphquery "github.com/c360/semstreams/graph/query"
	"github.com/c360/semstreams/natsclient"
	graphprocessor "github.com/c360/semstreams/processor/graph"
	"github.com/c360/semstreams/processor/graph/querymanager"
	"github.com/nats-io/nats.go"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

// Resolver provides GraphQL query and mutation resolution with NATS integration.
type Resolver struct {
	natsClient       *natsclient.Client
	graphQueryClient graphquery.Client
	logger           *slog.Logger
}

// queryEntitiesByType queries all entities of a specific type from GraphProcessor
func (r *Resolver) queryEntitiesByType(ctx context.Context, entityType string, limit int) ([]*graph.EntityState, error) {
	// Query by predicate to get entity IDs of this type
	req := graphprocessor.PredicateQueryRequest{
		Predicate: entityType,
	}

	reqData, err := json.Marshal(req)
	if err != nil {
		return nil, errors.WrapInvalid(err, "Resolver", "queryEntitiesByType", "marshal predicate query")
	}

	// Query GraphProcessor for entity IDs
	resp, err := r.natsClient.GetConnection().Request("graph.query.predicate", reqData, 5*time.Second)
	if err != nil {
		r.logger.Error("Failed to query by predicate", "error", err, "entity_type", entityType)
		return nil, errors.WrapTransient(err, "Resolver", "queryEntitiesByType", "query by predicate")
	}

	// Parse response to get entity IDs
	var queryResp graphprocessor.QueryResponse
	if err := json.Unmarshal(resp.Data, &queryResp); err != nil {
		return nil, errors.WrapInvalid(err, "Resolver", "queryEntitiesByType", "unmarshal query response")
	}

	if queryResp.Error != "" {
		return nil, fmt.Errorf("query error: %s", queryResp.Error)
	}

	// Extract entity IDs from response
	entityIDs, ok := queryResp.Data.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response format for entity IDs")
	}

	// Convert to string slice and apply limit
	ids := make([]string, 0, len(entityIDs))
	for i, id := range entityIDs {
		if limit > 0 && i >= limit {
			break
		}
		if idStr, ok := id.(string); ok {
			ids = append(ids, idStr)
		}
	}

	// If no entities found, return empty list
	if len(ids) == 0 {
		return []*graph.EntityState{}, nil
	}

	// Batch load entities
	return r.queryEntitiesByIDs(ctx, ids)
}

// queryEntitiesByIDs batch loads entities by their IDs
func (r *Resolver) queryEntitiesByIDs(ctx context.Context, entityIDs []string) ([]*graph.EntityState, error) {
	if len(entityIDs) == 0 {
		return []*graph.EntityState{}, nil
	}

	// Batch query for entities
	req := graphprocessor.EntitiesQueryRequest{
		EntityIDs: entityIDs,
	}

	reqData, err := json.Marshal(req)
	if err != nil {
		return nil, errors.WrapInvalid(err, "Resolver", "queryEntitiesByIDs", "marshal entities query")
	}

	resp, err := r.natsClient.GetConnection().Request("graph.query.entities", reqData, 5*time.Second)
	if err != nil {
		r.logger.Error("Failed to batch query entities", "error", err, "count", len(entityIDs))
		return nil, errors.WrapTransient(err, "Resolver", "queryEntitiesByIDs", "batch query entities")
	}

	// Parse response
	var queryResp graphprocessor.QueryResponse
	if err := json.Unmarshal(resp.Data, &queryResp); err != nil {
		return nil, errors.WrapInvalid(err, "Resolver", "queryEntitiesByIDs", "unmarshal batch response")
	}

	if queryResp.Error != "" {
		return nil, fmt.Errorf("batch query error: %s", queryResp.Error)
	}

	// Extract entities from response
	entitiesData, ok := queryResp.Data.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected batch response format")
	}

	// Convert to EntityState slice
	entities := make([]*graph.EntityState, 0, len(entitiesData))
	for _, entityData := range entitiesData {
		// Re-marshal and unmarshal to convert to EntityState
		entityJSON, err := json.Marshal(entityData)
		if err != nil {
			continue // Skip malformed entities
		}

		var entity graph.EntityState
		if err := json.Unmarshal(entityJSON, &entity); err != nil {
			continue // Skip malformed entities
		}

		entities = append(entities, &entity)
	}

	return entities, nil
}

// queryRelationshipsByType queries relationships from an entity filtered by edge type and direction
func (r *Resolver) queryRelationshipsByType(ctx context.Context, entityID string, edgeType string, direction string) ([]string, error) {
	// Query relationships from GraphProcessor
	req := graphprocessor.RelationshipsQueryRequest{
		EntityID:  entityID,
		Direction: querymanager.Direction(direction),
	}

	reqData, err := json.Marshal(req)
	if err != nil {
		return nil, errors.WrapInvalid(err, "Resolver", "queryRelationshipsByType", "marshal relationships query")
	}

	resp, err := r.natsClient.GetConnection().Request("graph.query.relationships", reqData, 5*time.Second)
	if err != nil {
		r.logger.Error("Failed to query relationships", "error", err, "entity_id", entityID, "edge_type", edgeType)
		return nil, errors.WrapTransient(err, "Resolver", "queryRelationshipsByType", "query relationships")
	}

	// Parse response
	var queryResp graphprocessor.QueryResponse
	if err := json.Unmarshal(resp.Data, &queryResp); err != nil {
		return nil, errors.WrapInvalid(err, "Resolver", "queryRelationshipsByType", "unmarshal response")
	}

	if queryResp.Error != "" {
		return nil, fmt.Errorf("relationship query error: %s", queryResp.Error)
	}

	// Extract relationships and filter by edge type
	relationshipsData, ok := queryResp.Data.([]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected relationships response format")
	}

	// Collect target entity IDs that match the edge type
	targetIDs := make([]string, 0)
	for _, relData := range relationshipsData {
		// Re-marshal and unmarshal to convert to Relationship struct
		relJSON, err := json.Marshal(relData)
		if err != nil {
			continue
		}

		var rel struct {
			FromEntityID string `json:"from_entity_id"`
			ToEntityID   string `json:"to_entity_id"`
			EdgeType     string `json:"edge_type"`
		}
		if err := json.Unmarshal(relJSON, &rel); err != nil {
			continue
		}

		// Filter by edge type
		if rel.EdgeType == edgeType {
			// Determine which entity ID to use based on direction
			if direction == "outgoing" {
				targetIDs = append(targetIDs, rel.ToEntityID)
			} else if direction == "incoming" {
				targetIDs = append(targetIDs, rel.FromEntityID)
			}
		}
	}

	return targetIDs, nil
}

// loadRelatedEntities loads entities related by a specific edge type
func (r *Resolver) loadRelatedEntities(ctx context.Context, entityID string, edgeType string, direction string) ([]*graph.EntityState, error) {
	// Query for relationship target IDs
	targetIDs, err := r.queryRelationshipsByType(ctx, entityID, edgeType, direction)
	if err != nil {
		return nil, err
	}

	if len(targetIDs) == 0 {
		return []*graph.EntityState{}, nil
	}

	// Batch load the target entities
	return r.queryEntitiesByIDs(ctx, targetIDs)
}

// SemanticSearchRequest represents a semantic search query
type SemanticSearchRequest struct {
	Query     string   `json:"query"`
	Types     []string `json:"types,omitempty"`
	Threshold float64  `json:"threshold,omitempty"`
	Limit     int      `json:"limit,omitempty"`
}

// SemanticSearchResults represents the response from semantic search
type SemanticSearchResults struct {
	Hits      []SemanticSearchHit `json:"hits"`
	Total     int                 `json:"total"`
	QueryTime time.Duration       `json:"query_time"`
}

// SemanticSearchHit represents a single search result with relevance score
type SemanticSearchHit struct {
	EntityID   string                 `json:"entity_id"`
	Score      float64                `json:"score"`
	Snippet    string                 `json:"snippet,omitempty"`
	Properties map[string]interface{} `json:"properties"`
	Timestamp  time.Time              `json:"timestamp"`
}

// querySemanticSearch performs semantic similarity search via GraphProcessor
func (r *Resolver) querySemanticSearch(ctx context.Context, query string, entityTypes []string, limit int) (*SemanticSearchResults, error) {
	// Build semantic search request
	req := SemanticSearchRequest{
		Query:     query,
		Types:     entityTypes,
		Threshold: 0.3, // Reasonable default for similarity threshold
		Limit:     limit,
	}

	reqData, err := json.Marshal(req)
	if err != nil {
		return nil, errors.WrapInvalid(err, "Resolver", "querySemanticSearch", "marshal semantic query")
	}

	// Query GraphProcessor's semantic search handler
	resp, err := r.natsClient.GetConnection().Request("graph.query.semantic", reqData, 10*time.Second)
	if err != nil {
		r.logger.Error("Failed to query semantic search", "error", err, "query", query)
		return nil, errors.WrapTransient(err, "Resolver", "querySemanticSearch", "semantic search query")
	}

	// Parse response
	var queryResp graphprocessor.QueryResponse
	if err := json.Unmarshal(resp.Data, &queryResp); err != nil {
		return nil, errors.WrapInvalid(err, "Resolver", "querySemanticSearch", "unmarshal response")
	}

	if queryResp.Error != "" {
		return nil, fmt.Errorf("semantic search error: %s", queryResp.Error)
	}

	// Extract search results from response
	resultsData, ok := queryResp.Data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected semantic search response format")
	}

	// Re-marshal and unmarshal to convert to SemanticSearchResults
	resultsJSON, err := json.Marshal(resultsData)
	if err != nil {
		return nil, errors.WrapInvalid(err, "Resolver", "querySemanticSearch", "marshal results")
	}

	var results SemanticSearchResults
	if err := json.Unmarshal(resultsJSON, &results); err != nil {
		return nil, errors.WrapInvalid(err, "Resolver", "querySemanticSearch", "unmarshal results")
	}

	return &results, nil
}

// subscribeToEntityUpdates subscribes to NATS subject for entity updates and streams them to a channel
// It filters by entity ID if provided and handles cleanup on context cancellation
func (r *Resolver) subscribeToEntityUpdates(ctx context.Context, subject string, filterID *string) (<-chan *graph.EntityState, error) {
	// Subscribe to NATS subject
	sub, err := r.natsClient.GetConnection().Subscribe(subject, func(msg *nats.Msg) {
		// This handler is registered but actual processing happens in the goroutine below
	})
	if err != nil {
		r.logger.Error("Failed to subscribe to entity updates", "error", err, "subject", subject)
		return nil, fmt.Errorf("failed to subscribe to %s: %w", subject, err)
	}

	// Create channel for streaming results
	updates := make(chan *graph.EntityState)

	// Start goroutine to listen for updates and stream them
	go func() {
		defer func() {
			close(updates)
			sub.Unsubscribe()
		}()

		// Create NATS channel subscription for async message delivery
		msgChan := make(chan *nats.Msg, 64)
		sub.Unsubscribe() // Unsubscribe the sync subscription
		sub, err = r.natsClient.GetConnection().ChanSubscribe(subject, msgChan)
		if err != nil {
			r.logger.Error("Failed to create channel subscription", "error", err)
			return
		}

		for {
			select {
			case <-ctx.Done():
				// Context cancelled - client disconnected
				return

			case msg, ok := <-msgChan:
				if !ok {
					// Channel closed
					return
				}

				// Parse entity state
				var entityState graph.EntityState
				if err := json.Unmarshal(msg.Data, &entityState); err != nil {
					r.logger.Warn("Failed to parse entity state", "error", err)
					continue
				}

				// Filter by ID if provided
				if filterID != nil && *filterID != "" {
					if entityState.Node.ID != *filterID {
						continue // Skip - doesn't match filter
					}
				}

				// Send update to channel (non-blocking)
				select {
				case updates <- &entityState:
				case <-ctx.Done():
					return
				default:
					// Channel full, skip this update
					r.logger.Warn("Subscription channel full, dropping update", "entity_id", entityState.Node.ID)
				}
			}
		}
	}()

	return updates, nil
}

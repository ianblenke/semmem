package graphql

import (
	"context"

	"github.com/c360/semstreams/gateway/graphql"
	"github.com/c360/semstreams/graph"
	"github.com/c360/semstreams/processor/graph/querymanager"
)

// BaseResolver provides the core query operations needed by generated GraphQL resolvers.
// It acts as a facade over QueryManager, providing a clean interface for:
//   - Entity lookups (by ID, by type, batch operations)
//   - Relationship traversal
//   - Semantic search
//
// This interface allows the generated field resolvers to work with any backend
// that implements these operations.
type BaseResolver interface {
	// QueryEntityByID retrieves a single entity by its ID
	QueryEntityByID(ctx context.Context, id string) (*Entity, error)

	// QueryEntitiesByIDs batch loads multiple entities by their IDs
	QueryEntitiesByIDs(ctx context.Context, ids []string) ([]*Entity, error)

	// QueryEntitiesByType queries all entities of a specific type
	QueryEntitiesByType(ctx context.Context, entityType string, limit int) ([]*Entity, error)

	// QueryRelationships queries relationships using filters (entity ID, direction, edge types)
	QueryRelationships(ctx context.Context, filters RelationshipFilters) ([]*Relationship, error)

	// SemanticSearch performs semantic similarity search
	SemanticSearch(ctx context.Context, query string, limit int) ([]*Entity, error)
}

// RelationshipFilters specifies criteria for querying relationships
type RelationshipFilters struct {
	EntityID  string   // Required: entity to query relationships for
	Direction string   // "incoming", "outgoing", or "both"
	EdgeTypes []string // Optional: filter by specific edge types
}

// Relationship represents an edge between entities in the graph
type Relationship struct {
	FromEntityID string
	ToEntityID   string
	EdgeType     string
}

// queryManagerResolver implements BaseResolver using QueryManager as the backend
type queryManagerResolver struct {
	queryMgr querymanager.Querier
}

// NewBaseResolver creates a BaseResolver that uses QueryManager as its backend.
// This is the production implementation that provides:
//   - Multi-tier caching for entity lookups
//   - Optimized relationship traversal
//   - Semantic search integration
func NewBaseResolver(queryMgr querymanager.Querier) BaseResolver {
	return &queryManagerResolver{
		queryMgr: queryMgr,
	}
}

// QueryEntityByID retrieves a single entity by ID
func (r *queryManagerResolver) QueryEntityByID(ctx context.Context, id string) (*Entity, error) {
	// Use QueryManager's cached entity lookup
	entityState, err := r.queryMgr.GetEntity(ctx, id)
	if err != nil {
		return nil, err
	}

	// Convert EntityState to GraphQL Entity (union type)
	return entityEntity(convertEntityStateToEntity(entityState))
}

// QueryEntitiesByIDs batch loads multiple entities
func (r *queryManagerResolver) QueryEntitiesByIDs(ctx context.Context, ids []string) ([]*Entity, error) {
	// Use QueryManager's batch entity lookup (with cache)
	entityStates, err := r.queryMgr.GetEntities(ctx, ids)
	if err != nil {
		return nil, err
	}

	// Convert to GraphQL entities
	entities := make([]*graphql.Entity, len(entityStates))
	for i, state := range entityStates {
		entities[i] = convertEntityStateToEntity(state)
	}
	return entitiesEntity(entities)
}

// QueryEntitiesByType queries all entities of a specific type
func (r *queryManagerResolver) QueryEntitiesByType(ctx context.Context, entityType string, limit int) ([]*Entity, error) {
	// Query by predicate to get entity IDs of this type
	entityIDs, err := r.queryMgr.QueryByPredicate(ctx, entityType)
	if err != nil {
		return nil, err
	}

	// Apply limit
	if limit > 0 && len(entityIDs) > limit {
		entityIDs = entityIDs[:limit]
	}

	// Batch load entities
	return r.QueryEntitiesByIDs(ctx, entityIDs)
}

// QueryRelationships queries relationships with filtering
func (r *queryManagerResolver) QueryRelationships(ctx context.Context, filters RelationshipFilters) ([]*Relationship, error) {
	// Use QueryManager's relationship query
	direction := querymanager.DirectionOutgoing
	switch filters.Direction {
	case "incoming":
		direction = querymanager.DirectionIncoming
	case "both":
		direction = querymanager.DirectionBoth
	}

	rels, err := r.queryMgr.QueryRelationships(ctx, filters.EntityID, direction)
	if err != nil {
		return nil, err
	}

	// Convert to GraphQL relationship type
	result := make([]*Relationship, 0, len(rels))
	for _, rel := range rels {
		// Filter by edge types if specified
		if len(filters.EdgeTypes) > 0 {
			found := false
			for _, edgeType := range filters.EdgeTypes {
				if rel.EdgeType == edgeType {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		result = append(result, &Relationship{
			FromEntityID: rel.FromEntityID,
			ToEntityID:   rel.ToEntityID,
			EdgeType:     rel.EdgeType,
		})
	}

	return result, nil
}

// SemanticSearch performs semantic similarity search
func (r *queryManagerResolver) SemanticSearch(ctx context.Context, query string, limit int) ([]*Entity, error) {
	// TODO: Implement when semantic search is available on QueryManager
	// For now, return empty results
	return []*Entity{}, nil
}

// convertEntityStateToEntity converts graph.EntityState to graphql.Entity
func convertEntityStateToEntity(state *graph.EntityState) *graphql.Entity {
	if state == nil {
		return nil
	}
	return &graphql.Entity{
		ID:         state.Node.ID,
		Type:       state.Node.Type,
		Properties: state.Node.Properties,
		UpdatedAt:  state.UpdatedAt,
	}
}

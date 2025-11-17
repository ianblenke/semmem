package decision

import (
	"time"
)

// Status represents the state of an architectural decision
type Status string

// Decision status constants define the lifecycle states of architectural decisions.
const (
	DecisionProposed   Status = "proposed"
	DecisionAccepted   Status = "accepted"
	DecisionRejected   Status = "rejected"
	DecisionSuperseded Status = "superseded"
	DecisionDeprecated Status = "deprecated"
)

// String returns the string representation of the status
func (s Status) String() string {
	return string(s)
}

// IsValid checks if the status is valid
func (s Status) IsValid() bool {
	switch s {
	case DecisionProposed, DecisionAccepted, DecisionRejected, DecisionSuperseded, DecisionDeprecated:
		return true
	}
	return false
}

// ParsedDecision represents an extracted architectural decision
type ParsedDecision struct {
	Entity          Entity
	SpecRefs        []string // References to specification files
	IssueRefs       []string // References to GitHub issues
	DiscussionRefs  []string // References to GitHub discussions
	PRRefs          []string // References to GitHub pull requests
	SupersededBy    string   // ID of decision that supersedes this one
	Supersedes      []string // IDs of decisions this one supersedes
}

// Entity represents the core decision data
type Entity struct {
	ID              string
	Title           string
	Status          Status
	Date            time.Time
	Context         string
	Problem         string
	Decision        string
	Rationale       string
	Consequences    Consequences
	DecisionMakers  []string
	Consulted       []string
	Informed        []string
	FilePath        string
	LastModified    time.Time
	Properties      map[string]interface{}
}

// Consequences captures the trade-offs of a decision
type Consequences struct {
	Positive []string `json:"positive,omitempty"`
	Negative []string `json:"negative,omitempty"`
	Neutral  []string `json:"neutral,omitempty"`
}

// EntityProperties converts Entity to a properties map for EntityState
func (e *Entity) EntityProperties() map[string]interface{} {
	props := map[string]interface{}{
		"title":         e.Title,
		"status":        e.Status.String(),
		"date":          e.Date.Format(time.RFC3339),
		"file_path":     e.FilePath,
		"last_modified": e.LastModified.Format(time.RFC3339),
	}

	if e.Context != "" {
		props["context"] = e.Context
	}
	if e.Problem != "" {
		props["problem"] = e.Problem
	}
	if e.Decision != "" {
		props["decision"] = e.Decision
	}
	if e.Rationale != "" {
		props["rationale"] = e.Rationale
	}

	if len(e.Consequences.Positive) > 0 || len(e.Consequences.Negative) > 0 || len(e.Consequences.Neutral) > 0 {
		props["consequences"] = map[string]interface{}{
			"positive": e.Consequences.Positive,
			"negative": e.Consequences.Negative,
			"neutral":  e.Consequences.Neutral,
		}
	}

	if len(e.DecisionMakers) > 0 {
		props["decision_makers"] = e.DecisionMakers
	}
	if len(e.Consulted) > 0 {
		props["consulted"] = e.Consulted
	}
	if len(e.Informed) > 0 {
		props["informed"] = e.Informed
	}

	// Merge custom properties
	for k, v := range e.Properties {
		if _, exists := props[k]; !exists {
			props[k] = v
		}
	}

	return props
}

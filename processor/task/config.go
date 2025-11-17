package task

// Config holds configuration for the Processor component
type Config struct {
	// InputSubject is the NATS subject to receive file events
	// Example: "semmem.file_events.tasks"
	InputSubject string `json:"input_subject"`

	// OutputSubject is the NATS subject to emit task processing events (optional)
	// Example: "semmem.task_events"
	OutputSubject string `json:"output_subject,omitempty"`

	// GitHub configuration (matches input component standard)
	Owner       string `json:"owner"`        // Repository owner (e.g., "c360")
	Repo        string `json:"repo"`         // Repository name (e.g., "semmem")
	GitHubToken string `json:"github_token"` // Access token (loaded from env)

	// Issue creation settings
	AutoCreateIssues bool     `json:"auto_create_issues"` // Auto-create issues (default: false)
	IssueLabels      []string `json:"issue_labels"`       // Labels to add to all created issues
	IssuePrefix      string   `json:"issue_prefix"`       // Prefix for issue titles (e.g., "[Spec-Kit]")

	// NATS KV bucket for task→issue mappings
	MappingKVBucket string `json:"mapping_kv_bucket"` // Default: "semmem_task_mappings"

	// Filtering
	SpecPaths []string `json:"spec_paths"` // Paths to watch (e.g., [".specify/specs"])
}

// DefaultConfig returns a default configuration
func DefaultConfig() Config {
	return Config{
		InputSubject:     "semmem.file_events.tasks",
		OutputSubject:    "semmem.task_events",
		AutoCreateIssues: false, // Require explicit opt-in
		IssueLabels:      []string{"spec-kit", "automated"},
		IssuePrefix:      "[Spec-Kit]",
		MappingKVBucket:  "semmem_task_mappings",
		SpecPaths:        []string{".specify/specs"},
	}
}

// Validate checks if configuration is valid
func (c Config) Validate() error {
	if c.InputSubject == "" {
		return ErrInvalidConfig("input_subject is required")
	}
	if c.Owner == "" {
		return ErrInvalidConfig("owner is required")
	}
	if c.Repo == "" {
		return ErrInvalidConfig("repo is required")
	}
	if c.GitHubToken == "" {
		return ErrInvalidConfig("github_token is required")
	}
	if c.MappingKVBucket == "" {
		return ErrInvalidConfig("mapping_kv_bucket is required")
	}
	return nil
}

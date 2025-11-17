package task

// Task represents a parsed task from a checklist file
type Task struct {
	// Raw text of the task (without checkbox)
	Text string

	// Metadata extracted from task
	Priority  string   // P1, P2, P3, etc.
	Assignee  string   // @username
	Labels    []string // backend, security, etc.
	Estimate  string   // 1 day, 3 days, etc.
	DependsOn []string // Task dependencies (#123, other task IDs)

	// Location in source file
	FilePath string // Path to checklist file
	LineNum  int    // Line number in file

	// Computed hash for idempotency
	Hash string // SHA-256 of normalized text
}

// File represents a parsed checklist markdown file
type File struct {
	// Source file information
	Path     string // Relative path from repo root
	SpecID   string // Spec this task file belongs to (001-jwt-auth)
	SpecPath string // Path to the spec.md file

	// Parsed tasks
	Tasks []Task

	// Metadata
	LastModified int64 // Unix milliseconds
}

// Mapping stores the relationship between a task and its GitHub issue
type Mapping struct {
	TaskHash     string `json:"task_hash"`      // SHA-256 of task text
	SpecID       string `json:"spec_id"`        // Spec ID (001-jwt-auth)
	TaskFile     string `json:"task_file"`      // Path to checklist file
	TaskLine     int    `json:"task_line"`      // Line number in file
	TaskText     string `json:"task_text"`      // Original task text
	IssueNumber  int    `json:"issue_number"`   // GitHub issue number
	IssueURL     string `json:"issue_url"`      // Full GitHub issue URL
	CreatedAt    int64  `json:"created_at"`     // Unix seconds
	LastSyncedAt int64  `json:"last_synced_at"` // Unix seconds
}

package task

import "fmt"

// Error types for task processor
var (
	// ErrInvalidConfig indicates invalid configuration
	ErrInvalidConfig = func(msg string) error {
		return fmt.Errorf("invalid config: %s", msg)
	}

	// ErrTaskAlreadyCreated indicates task already has an issue
	ErrTaskAlreadyCreated = func(taskHash string, issueNumber int) error {
		return fmt.Errorf("task %s already has issue #%d", taskHash, issueNumber)
	}

	// ErrMappingNotFound indicates no mapping exists for task
	ErrMappingNotFound = func(taskHash string) error {
		return fmt.Errorf("no mapping found for task %s", taskHash)
	}

	// ErrGitHubAPI indicates GitHub API error
	ErrGitHubAPI = func(operation string, err error) error {
		return fmt.Errorf("github API error during %s: %w", operation, err)
	}

	// ErrParseTask indicates task parsing error
	ErrParseTask = func(filePath string, err error) error {
		return fmt.Errorf("failed to parse task file %s: %w", filePath, err)
	}
)

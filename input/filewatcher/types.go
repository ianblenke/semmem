package filewatcher

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// FileEvent represents a file system change event
type FileEvent struct {
	Path         string `json:"path"`          // File path
	Operation    string `json:"operation"`     // created, modified, deleted
	Size         int64  `json:"size"`          // File size in bytes
	ModTime      int64  `json:"mod_time"`      // Modification time (Unix milliseconds)
	ContentHash  string `json:"content_hash"`  // SHA-256 hash of content
	AbsolutePath string `json:"absolute_path"` // Absolute file path
}

// FileOperation constants
const (
	OperationCreated  = "created"
	OperationModified = "modified"
	OperationDeleted  = "deleted"
)

// NewFileEvent creates a FileEvent from a file path
func NewFileEvent(path string, operation string) (*FileEvent, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path: %w", err)
	}

	event := &FileEvent{
		Path:         path,
		AbsolutePath: absPath,
		Operation:    operation,
	}

	// For deleted files, we can't stat or hash
	if operation == OperationDeleted {
		return event, nil
	}

	// Get file info
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("failed to stat file: %w", err)
	}

	event.Size = info.Size()
	event.ModTime = info.ModTime().UnixMilli()

	// Compute content hash
	hash, err := computeFileHash(path)
	if err != nil {
		// Log error but don't fail - hash is optional
		event.ContentHash = ""
	} else {
		event.ContentHash = hash
	}

	return event, nil
}

// computeFileHash computes SHA-256 hash of file content
func computeFileHash(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("failed to hash file: %w", err)
	}

	return "sha256:" + hex.EncodeToString(hash.Sum(nil)), nil
}

// MatchesPattern checks if a file path matches any of the patterns
func MatchesPattern(path string, patterns []string) bool {
	filename := filepath.Base(path)

	for _, pattern := range patterns {
		matched, err := filepath.Match(pattern, filename)
		if err != nil {
			continue // Skip invalid patterns
		}
		if matched {
			return true
		}
	}

	return false
}

// MatchesIgnorePattern checks if a file should be ignored
func MatchesIgnorePattern(path string, ignorePatterns []string) bool {
	for _, pattern := range ignorePatterns {
		// Support directory patterns like .git/*
		if matched, _ := filepath.Match(pattern, path); matched {
			return true
		}

		// Check if path contains ignored directory
		if filepath.Dir(path) == filepath.Clean(pattern) {
			return true
		}
	}

	return false
}

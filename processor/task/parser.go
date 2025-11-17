package task

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"fmt"
	"regexp"
	"strings"
)

var (
	// Match checkbox tasks: "- [ ] Task text" or "- [x] Task text"
	taskPattern = regexp.MustCompile(`^\s*-\s*\[([ xX])\]\s+(.+)$`)

	// Match priority: "**P1**" or "**P2**"
	priorityPattern = regexp.MustCompile(`\*\*P(\d+)\*\*`)

	// Match assignee: "Assignee: @username" or "@username"
	assigneePattern = regexp.MustCompile(`(?:Assignee:\s*)?@(\S+)`)

	// Match labels: "Labels: backend, security"
	labelsPattern = regexp.MustCompile(`Labels:\s*\[?([^\]]+)\]?`)

	// Match estimate: "Estimate: 2 days" or "Est: 3d"
	estimatePattern = regexp.MustCompile(`Estimate:\s*(.+)`)

	// Match dependencies: "Depends on: #123" or "Depends: task-id"
	dependsPattern = regexp.MustCompile(`Depends(?:\s+on)?:\s*(.+?)(?:\s|$)`)

	// Match issue references: #123
	issueRefPattern = regexp.MustCompile(`#(\d+)`)
)

// ParseFile parses a task checklist markdown file
func ParseFile(content []byte, filePath string) (*File, error) {
	taskFile := &File{
		Path:  filePath,
		Tasks: []Task{},
	}

	// Extract spec ID from path (.../001-jwt-auth/checklists/tasks.md -> 001-jwt-auth)
	taskFile.SpecID = extractSpecID(filePath)
	taskFile.SpecPath = buildSpecPath(filePath)

	scanner := bufio.NewScanner(bytes.NewReader(content))
	lineNum := 0
	var currentTask *Task
	var taskLines []string // Accumulate lines for multi-line tasks

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		// Check if this is a task line (checkbox)
		if matches := taskPattern.FindStringSubmatch(line); matches != nil {
			// Save previous task if exists
			if currentTask != nil {
				currentTask.Text = strings.Join(taskLines, " ")
				currentTask.Hash = computeTaskHash(currentTask.Text)
				taskFile.Tasks = append(taskFile.Tasks, *currentTask)
			}

			// Start new task
			checked := matches[1] != " " // true if [x] or [X]
			taskText := matches[2]

			currentTask = &Task{
				FilePath: filePath,
				LineNum:  lineNum,
			}
			taskLines = []string{taskText}

			// Extract metadata from first line
			extractTaskMetadata(currentTask, taskText)

			// Skip completed tasks (we only create issues for uncompleted tasks)
			if checked {
				currentTask = nil
				taskLines = nil
			}
		} else if currentTask != nil && strings.HasPrefix(strings.TrimSpace(line), "-") {
			// This is a continuation line for the current task (sub-bullet)
			taskLines = append(taskLines, strings.TrimSpace(line))
			extractTaskMetadata(currentTask, line)
		}
	}

	// Save last task
	if currentTask != nil {
		currentTask.Text = strings.Join(taskLines, " ")
		currentTask.Hash = computeTaskHash(currentTask.Text)
		taskFile.Tasks = append(taskFile.Tasks, *currentTask)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error scanning task file: %w", err)
	}

	return taskFile, nil
}

// extractTaskMetadata extracts metadata from a task line
func extractTaskMetadata(task *Task, line string) {
	// Priority
	if matches := priorityPattern.FindStringSubmatch(line); matches != nil {
		if task.Priority == "" { // Only set if not already set
			task.Priority = "P" + matches[1]
		}
	}

	// Assignee
	if matches := assigneePattern.FindStringSubmatch(line); matches != nil {
		if task.Assignee == "" {
			task.Assignee = matches[1]
		}
	}

	// Labels
	if matches := labelsPattern.FindStringSubmatch(line); matches != nil {
		labelStr := strings.TrimSpace(matches[1])
		labels := strings.Split(labelStr, ",")
		for _, label := range labels {
			trimmed := strings.TrimSpace(label)
			if trimmed != "" && !contains(task.Labels, trimmed) {
				task.Labels = append(task.Labels, trimmed)
			}
		}
	}

	// Estimate
	if matches := estimatePattern.FindStringSubmatch(line); matches != nil {
		if task.Estimate == "" {
			task.Estimate = strings.TrimSpace(matches[1])
		}
	}

	// Dependencies
	if matches := dependsPattern.FindStringSubmatch(line); matches != nil {
		depStr := strings.TrimSpace(matches[1])
		deps := strings.Split(depStr, ",")
		for _, dep := range deps {
			trimmed := strings.TrimSpace(dep)
			if trimmed != "" && !contains(task.DependsOn, trimmed) {
				task.DependsOn = append(task.DependsOn, trimmed)
			}
		}
	}
}

// extractSpecID extracts spec ID from file path
// Example: ".specify/specs/001-jwt-auth/checklists/tasks.md" -> "001-jwt-auth"
// Example: "test/fixtures/speckit/001-jwt-auth/checklists/tasks.md" -> "001-jwt-auth"
func extractSpecID(filePath string) string {
	parts := strings.Split(filePath, "/")
	for i, part := range parts {
		// Look for "specs" or "speckit" directory
		if (part == "specs" || part == "speckit") && i+1 < len(parts) {
			return parts[i+1]
		}
	}
	return ""
}

// buildSpecPath builds path to spec.md from checklist path
// Example: ".../001-jwt-auth/checklists/tasks.md" -> ".../001-jwt-auth/spec.md"
func buildSpecPath(checklistPath string) string {
	// Remove /checklists/filename.md and add /spec.md
	idx := strings.Index(checklistPath, "/checklists/")
	if idx == -1 {
		return ""
	}
	return checklistPath[:idx] + "/spec.md"
}

// computeTaskHash computes SHA-256 hash of normalized task text
func computeTaskHash(text string) string {
	// Normalize: lowercase, trim whitespace, remove extra spaces
	normalized := strings.ToLower(strings.TrimSpace(text))
	normalized = regexp.MustCompile(`\s+`).ReplaceAllString(normalized, " ")

	hash := sha256.Sum256([]byte(normalized))
	return fmt.Sprintf("%x", hash)
}

// contains checks if slice contains string
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

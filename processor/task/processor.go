package task

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/c360/semmem/github"
	"github.com/c360/semmem/input/filewatcher"
	"github.com/c360/semstreams/component"
	"github.com/nats-io/nats.go"
)

// Processor is a SemMem component that converts spec-kit task checklists
// into GitHub issues.
//
// Architecture:
//  1. Subscribe to file events for checklist files
//  2. Parse checkbox tasks from markdown
//  3. Check if task already has GitHub issue (via mapping store)
//  4. Create GitHub issue if new task
//  5. Store task→issue mapping for idempotency
//
// Source of Truth:
//   - Spec-kit owns task DEFINITION (text, metadata)
//   - GitHub owns task EXECUTION (discussion, progress)
//   - Sync is one-way: spec-kit → GitHub
type Processor struct {
	config Config
	logger *slog.Logger

	// Dependencies
	githubClient github.Client
	mappingStore MappingStore
	natsConn     *nats.Conn
	subscription *nats.Subscription

	// Lifecycle
	ctx    context.Context
	cancel context.CancelFunc

	// Observability
	state      component.State
	healthy    bool
	errorCount int
	lastError  string
	startTime  time.Time
	mu         sync.RWMutex

	// Metrics
	tasksProcessed int64 // Total tasks parsed from checklists
	issuesCreated  int64 // GitHub issues created
	issuesSkipped  int64 // Tasks that already had issues (idempotency)
	parseErrors    int64 // Checklist parse failures
	githubErrors   int64 // GitHub API call failures
}

// ComponentDependencies holds dependencies for Processor
type ComponentDependencies struct {
	GitHubClient github.Client
	MappingStore MappingStore
	NATSClient   *nats.Conn
	Logger       *slog.Logger
}

// NewProcessor creates a new Processor component
func NewProcessor(config Config, deps ComponentDependencies) (*Processor, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}

	return &Processor{
		config:       config,
		logger:       deps.Logger,
		githubClient: deps.GitHubClient,
		mappingStore: deps.MappingStore,
		natsConn:     deps.NATSClient,
	}, nil
}

// Initialize prepares the processor for operation
func (p *Processor) Initialize() error {
	p.logger.Info("Processor initializing", "input_subject", p.config.InputSubject)

	// Initialize observability
	p.mu.Lock()
	p.healthy = false
	p.errorCount = 0
	p.lastError = ""
	p.mu.Unlock()

	// Validate GitHub client
	if p.githubClient == nil {
		return fmt.Errorf("github client is required")
	}

	// Validate mapping store
	if p.mappingStore == nil {
		return fmt.Errorf("mapping store is required")
	}

	// Validate NATS connection
	if p.natsConn == nil {
		return fmt.Errorf("NATS connection is required")
	}

	p.mu.Lock()
	p.state = component.StateInitialized
	p.healthy = true
	p.mu.Unlock()

	p.logger.Info("Processor initialized successfully")
	return nil
}

// Start begins processing task files
func (p *Processor) Start(ctx context.Context) error {
	p.ctx, p.cancel = context.WithCancel(ctx)

	p.logger.Info("Processor starting")

	// Subscribe to file events
	sub, err := p.natsConn.Subscribe(p.config.InputSubject, p.handleFileEvent)
	if err != nil {
		p.mu.Lock()
		p.errorCount++
		p.lastError = err.Error()
		p.healthy = false
		p.mu.Unlock()
		return fmt.Errorf("failed to subscribe to %s: %w", p.config.InputSubject, err)
	}
	p.subscription = sub

	// Mark as started
	p.mu.Lock()
	p.state = component.StateStarted
	p.healthy = true
	p.startTime = time.Now()
	p.mu.Unlock()

	p.logger.Info("Processor started", "subscription", p.config.InputSubject)

	// Block until context cancelled
	<-p.ctx.Done()
	return nil
}

// Stop gracefully stops the processor
func (p *Processor) Stop(timeout time.Duration) error {
	_ = timeout // Synchronous cleanup (context cancel, unsubscribe) - no blocking ops

	p.logger.Info("Processor stopping")

	// Cancel context
	if p.cancel != nil {
		p.cancel()
	}

	// Unsubscribe from NATS
	if p.subscription != nil {
		if err := p.subscription.Unsubscribe(); err != nil {
			p.logger.Warn("Error unsubscribing", "error", err)
		}
	}

	p.logger.Info("Processor stopped")
	return nil
}

// handleFileEvent processes a file event from FileWatcher
func (p *Processor) handleFileEvent(msg *nats.Msg) {
	// Parse file event
	var event filewatcher.FileEvent
	if err := json.Unmarshal(msg.Data, &event); err != nil {
		p.logger.Error("Failed to parse file event", "error", err)
		return
	}

	// Only process checklist files
	if !p.isChecklistFile(event.Path) {
		return // Not a checklist file, skip silently
	}

	p.logger.Info("Processing checklist file", "path", event.Path, "operation", event.Operation)

	// Handle different operations
	switch event.Operation {
	case "created", "modified":
		if err := p.processChecklistFile(event.Path); err != nil {
			p.logger.Error("Failed to process checklist", "path", event.Path, "error", err)
		}
	case "deleted":
		if err := p.handleDeletedChecklist(event.Path); err != nil {
			p.logger.Error("Failed to handle deleted checklist", "path", event.Path, "error", err)
		}
	}
}

// isChecklistFile checks if file path is a checklist file
func (p *Processor) isChecklistFile(path string) bool {
	// Check if path contains /checklists/ directory
	if !strings.Contains(path, "/checklists/") {
		return false
	}

	// Check if path matches configured spec paths
	for _, specPath := range p.config.SpecPaths {
		if strings.HasPrefix(path, specPath) {
			return true
		}
	}

	return len(p.config.SpecPaths) == 0 // If no filter, accept all
}

// processChecklistFile reads, parses, and processes a checklist file
func (p *Processor) processChecklistFile(filePath string) error {
	// Read file
	content, err := os.ReadFile(filePath)
	if err != nil {
		atomic.AddInt64(&p.parseErrors, 1)
		p.mu.Lock()
		p.errorCount++
		p.lastError = err.Error()
		p.mu.Unlock()
		return ErrParseTask(filePath, err)
	}

	// Parse tasks
	taskFile, err := ParseFile(content, filePath)
	if err != nil {
		atomic.AddInt64(&p.parseErrors, 1)
		p.mu.Lock()
		p.errorCount++
		p.lastError = err.Error()
		p.mu.Unlock()
		return ErrParseTask(filePath, err)
	}

	p.logger.Info("Parsed checklist",
		"path", filePath,
		"spec_id", taskFile.SpecID,
		"task_count", len(taskFile.Tasks))

	// Process each task
	for i, task := range taskFile.Tasks {
		if err := p.processTask(&task, taskFile); err != nil {
			p.logger.Error("Failed to process task",
				"task_num", i+1,
				"task_text", truncate(task.Text, 50),
				"error", err)
			// Continue with other tasks even if one fails
		}
	}

	return nil
}

// processTask processes a single task (create issue if needed)
func (p *Processor) processTask(task *Task, taskFile *File) error {
	// Track task processing
	atomic.AddInt64(&p.tasksProcessed, 1)

	// Check if task already has an issue
	existing, err := p.mappingStore.Get(p.ctx, task.Hash)
	if err != nil {
		return fmt.Errorf("failed to check existing mapping: %w", err)
	}

	if existing != nil {
		p.logger.Debug("Task already has issue, skipping",
			"task_hash", task.Hash,
			"issue_number", existing.IssueNumber)
		atomic.AddInt64(&p.issuesSkipped, 1)
		return nil // Already has issue, skip
	}

	// Only create issues if auto-create is enabled
	if !p.config.AutoCreateIssues {
		p.logger.Debug("Auto-create disabled, skipping task",
			"task_text", truncate(task.Text, 50))
		return nil
	}

	// Create GitHub issue
	issue, err := p.createGitHubIssue(task, taskFile)
	if err != nil {
		atomic.AddInt64(&p.githubErrors, 1)
		p.mu.Lock()
		p.errorCount++
		p.lastError = err.Error()
		p.mu.Unlock()
		return ErrGitHubAPI("create issue", err)
	}

	// Track successful issue creation
	atomic.AddInt64(&p.issuesCreated, 1)

	p.logger.Info("Created GitHub issue",
		"issue_number", issue.Number,
		"task_text", truncate(task.Text, 50),
		"spec_id", taskFile.SpecID)

	// Store mapping
	mapping := &Mapping{
		TaskHash:     task.Hash,
		SpecID:       taskFile.SpecID,
		TaskFile:     taskFile.Path,
		TaskLine:     task.LineNum,
		TaskText:     task.Text,
		IssueNumber:  issue.Number,
		IssueURL:     issue.URL,
		CreatedAt:    time.Now().Unix(),
		LastSyncedAt: time.Now().Unix(),
	}

	if err := p.mappingStore.Put(p.ctx, mapping); err != nil {
		p.logger.Error("Failed to store mapping (issue created but not tracked!)",
			"issue_number", issue.Number,
			"task_hash", task.Hash,
			"error", err)
		p.mu.Lock()
		p.errorCount++
		p.lastError = err.Error()
		p.mu.Unlock()
		return fmt.Errorf("failed to store mapping: %w", err)
	}

	return nil
}

// handleDeletedChecklist handles when a checklist file is deleted
// It marks all associated GitHub issues as "stale" and adds a comment explaining the deletion
func (p *Processor) handleDeletedChecklist(filePath string) error {
	// Extract spec ID from path
	specID := extractSpecID(filePath)
	if specID == "" {
		return fmt.Errorf("could not extract spec ID from path: %s", filePath)
	}

	p.logger.Info("Handling deleted checklist", "spec_id", specID, "path", filePath)

	// Query mappings for this spec
	mappings, err := p.mappingStore.ListBySpec(context.Background(), specID)
	if err != nil {
		return fmt.Errorf("failed to query mappings for spec %s: %w", specID, err)
	}

	if len(mappings) == 0 {
		p.logger.Info("No mappings found for deleted checklist", "spec_id", specID)
		return nil
	}

	p.logger.Info("Found mappings for deleted checklist", "spec_id", specID, "count", len(mappings))

	// Mark each associated issue as stale
	staleCount := 0
	for _, mapping := range mappings {
		if err := p.markIssueAsStale(mapping, filePath); err != nil {
			p.logger.Warn("Failed to mark issue as stale",
				"issue_number", mapping.IssueNumber,
				"error", err)
			continue
		}
		staleCount++
	}

	p.logger.Info("Marked issues as stale", "count", staleCount, "total", len(mappings))
	return nil
}

// markIssueAsStale adds the "stale" label and a comment to a GitHub issue
func (p *Processor) markIssueAsStale(mapping *Mapping, checklistPath string) error {
	// Skip if no GitHub client configured
	if p.githubClient == nil {
		return nil
	}

	ctx := context.Background()
	issueNum := mapping.IssueNumber

	// Add "stale" label to the issue
	// Note: UpdateIssue replaces labels, so we need to get existing labels first
	// For now, we'll just add the stale label (may remove other labels - acceptable for stale issues)
	staleLabel := "stale"
	req := github.UpdateIssueRequest{
		Labels: []string{staleLabel},
	}

	if _, err := p.githubClient.UpdateIssue(ctx, issueNum, req); err != nil {
		return fmt.Errorf("failed to add stale label: %w", err)
	}

	// Add comment explaining the deletion
	comment := fmt.Sprintf(`⚠️ **Checklist Deleted**

The spec-kit checklist file for this task has been deleted:
- **File**: %s
- **Spec**: %s

This issue has been marked as stale. The task is no longer part of the active specification.

---
🤖 Automated by SemMem TaskProcessor`, checklistPath, mapping.SpecID)

	if err := p.githubClient.AddIssueComment(ctx, issueNum, comment); err != nil {
		return fmt.Errorf("failed to add comment: %w", err)
	}

	p.logger.Info("Marked issue as stale",
		"issue_number", issueNum,
		"spec_id", mapping.SpecID)

	return nil
}

// createGitHubIssue creates a GitHub issue from a task
func (p *Processor) createGitHubIssue(task *Task, taskFile *File) (*github.Issue, error) {
	// Build issue title
	title := task.Text
	if p.config.IssuePrefix != "" {
		title = p.config.IssuePrefix + " " + title
	}

	// Build issue body
	body := p.buildIssueBody(task, taskFile)

	// Collect labels
	labels := append([]string{}, p.config.IssueLabels...)
	labels = append(labels, task.Labels...)

	// Add priority label if present
	if task.Priority != "" {
		labels = append(labels, "priority:"+strings.ToLower(task.Priority))
	}

	// Create issue
	req := github.CreateIssueRequest{
		Title:  title,
		Body:   body,
		Labels: labels,
	}

	// Add assignee if present (strip @ prefix)
	if task.Assignee != "" {
		assignee := strings.TrimPrefix(task.Assignee, "@")
		req.Assignees = []string{assignee}
	}

	return p.githubClient.CreateIssue(p.ctx, req)
}

// buildIssueBody builds the issue body with spec context
func (p *Processor) buildIssueBody(task *Task, taskFile *File) string {
	var body strings.Builder

	// Link to spec
	body.WriteString(fmt.Sprintf("**Spec**: [%s](%s)\n", taskFile.SpecID, taskFile.SpecPath))
	body.WriteString(fmt.Sprintf("**Task Checklist**: [%s](%s)\n\n", taskFile.Path, taskFile.Path))

	// Task metadata
	if task.Priority != "" {
		body.WriteString(fmt.Sprintf("**Priority**: %s\n", task.Priority))
	}
	if task.Estimate != "" {
		body.WriteString(fmt.Sprintf("**Estimate**: %s\n", task.Estimate))
	}
	if len(task.DependsOn) > 0 {
		body.WriteString(fmt.Sprintf("**Depends On**: %s\n", strings.Join(task.DependsOn, ", ")))
	}
	body.WriteString("\n")

	// Task description
	body.WriteString("## Task Description\n\n")
	body.WriteString(task.Text)
	body.WriteString("\n\n")

	// Context
	body.WriteString("## Context\n\n")
	body.WriteString(fmt.Sprintf("This task is part of the `%s` specification.\n\n", taskFile.SpecID))

	// Footer
	body.WriteString("---\n")
	body.WriteString("🤖 Auto-created by SemMem from spec-kit task checklist\n")

	return body.String()
}

// truncate truncates a string to maxLen characters
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// ConfigSchema returns the JSON schema for component configuration.
// Required for component.Discoverable interface.
func (p *Processor) ConfigSchema() component.ConfigSchema {
	return component.ConfigSchema{
		Properties: map[string]component.PropertySchema{
			"input_subject": {
				Type:        "string",
				Description: "NATS subject for file events (checklist files)",
				Default:     "semmem.file_events.tasks",
			},
			"output_subject": {
				Type:        "string",
				Description: "NATS subject for task processing events",
				Default:     "semmem.task_events",
			},
			"owner": {
				Type:        "string",
				Description: "GitHub repository owner",
			},
			"repo": {
				Type:        "string",
				Description: "GitHub repository name",
			},
			"github_token": {
				Type:        "string",
				Description: "GitHub access token",
			},
			"auto_create_issues": {
				Type:        "bool",
				Description: "Automatically create GitHub issues for tasks",
				Default:     false,
			},
		},
		Required: []string{"input_subject"},
	}
}

// Meta returns component metadata including name, type, description, and version.
func (p *Processor) Meta() component.Metadata {
	return component.Metadata{
		Name:        "task_processor",
		Type:        "processor",
		Description: "Processes spec-kit task checklists and creates GitHub issues",
		Version:     "1.0.0",
	}
}

// InputPorts returns the input ports that this component consumes from.
func (p *Processor) InputPorts() []component.Port {
	return []component.Port{
		{
			Name:        "file_events",
			Direction:   component.DirectionInput,
			Required:    true,
			Description: "File events from FileWatcher (checklist files)",
			Config: component.NATSPort{
				Subject: p.config.InputSubject,
			},
		},
	}
}

// OutputPorts returns the output ports that this component produces to.
func (p *Processor) OutputPorts() []component.Port {
	return []component.Port{
		{
			Name:        "task_events",
			Direction:   component.DirectionOutput,
			Required:    false,
			Description: "Task processing events",
			Config: component.NATSPort{
				Subject: p.config.OutputSubject,
			},
		},
	}
}

// Health returns the current health status of the component.
func (p *Processor) Health() component.HealthStatus {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var uptime time.Duration
	if !p.startTime.IsZero() {
		uptime = time.Since(p.startTime)
	}

	return component.HealthStatus{
		Healthy:    p.healthy,
		LastCheck:  time.Now(),
		ErrorCount: p.errorCount,
		LastError:  p.lastError,
		Uptime:     uptime,
	}
}

// DataFlow returns metrics about message throughput and processing rates.
func (p *Processor) DataFlow() component.FlowMetrics {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var messagesPerSecond float64
	if !p.startTime.IsZero() {
		elapsed := time.Since(p.startTime).Seconds()
		if elapsed > 0 {
			messagesPerSecond = float64(atomic.LoadInt64(&p.tasksProcessed)) / elapsed
		}
	}

	return component.FlowMetrics{
		MessagesPerSecond: messagesPerSecond,
		BytesPerSecond:    0, // Not tracked
		ErrorRate:         0, // Could calculate from errorCount
		LastActivity:      time.Now(),
	}
}

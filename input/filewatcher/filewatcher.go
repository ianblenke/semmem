package filewatcher

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/c360/semstreams/component"
	"github.com/c360/semstreams/errors"
	"github.com/c360/semstreams/natsclient"
)

// FileWatcher monitors filesystem directories and emits change events
type FileWatcher struct {
	config       Config
	natsClient   *natsclient.Client
	logger       *slog.Logger
	watcher      *fsnotify.Watcher
	state        component.State
	healthy      bool
	errorCount   int
	lastError    string
	startTime    time.Time
	lastActivity time.Time
	msgCount     uint64
	mu           sync.RWMutex

	// Debouncing
	debounceMap map[string]*time.Timer
	debounceMu  sync.Mutex
}

// ComponentDependencies are the dependencies required by FileWatcher
type ComponentDependencies struct {
	NATSClient *natsclient.Client
	Logger     *slog.Logger
}

// NewFileWatcher creates a new FileWatcher component
func NewFileWatcher(cfg Config, deps ComponentDependencies) (*FileWatcher, error) {
	if err := cfg.Validate(); err != nil {
		return nil, errors.WrapInvalid(err, "FileWatcher", "NewFileWatcher", "validate config")
	}

	if deps.NATSClient == nil {
		return nil, errors.WrapFatal(
			fmt.Errorf("nil NATS client"),
			"FileWatcher", "NewFileWatcher", "NATS client required")
	}

	logger := deps.Logger
	if logger == nil {
		logger = slog.Default()
	}

	return &FileWatcher{
		config:      cfg,
		natsClient:  deps.NATSClient,
		logger:      logger,
		state:       component.StateCreated,
		healthy:     true,
		debounceMap: make(map[string]*time.Timer),
	}, nil
}

// Initialize sets up the file watcher
func (fw *FileWatcher) Initialize() error {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	if fw.state != component.StateCreated {
		return errors.WrapInvalid(
			fmt.Errorf("invalid state: %s", fw.state),
			"FileWatcher", "Initialize", "component already initialized")
	}

	// Create fsnotify watcher
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return errors.WrapTransient(err, "FileWatcher", "Initialize", "create fsnotify watcher")
	}
	fw.watcher = watcher

	// Add watch paths
	for _, path := range fw.config.WatchPaths {
		absPath, err := filepath.Abs(path)
		if err != nil {
			fw.watcher.Close()
			return errors.WrapInvalid(err, "FileWatcher", "Initialize",
				fmt.Sprintf("resolve absolute path for %s", path))
		}

		// Check if path exists
		if _, err := os.Stat(absPath); err != nil {
			fw.watcher.Close()
			return errors.WrapInvalid(err, "FileWatcher", "Initialize",
				fmt.Sprintf("watch path does not exist: %s", absPath))
		}

		// Add path to watcher
		if err := fw.watcher.Add(absPath); err != nil {
			fw.watcher.Close()
			return errors.WrapTransient(err, "FileWatcher", "Initialize",
				fmt.Sprintf("add watch path %s", absPath))
		}

		fw.logger.Info("Added watch path",
			"path", absPath,
			"recursive", fw.config.Recursive)

		// If recursive, add subdirectories
		if fw.config.Recursive {
			if err := fw.addSubdirectories(absPath); err != nil {
				fw.watcher.Close()
				return errors.WrapTransient(err, "FileWatcher", "Initialize",
					fmt.Sprintf("add subdirectories for %s", absPath))
			}
		}
	}

	fw.state = component.StateInitialized
	fw.logger.Info("FileWatcher initialized",
		"watch_paths", fw.config.WatchPaths,
		"patterns", fw.config.Patterns)

	return nil
}

// Start begins watching for file changes
func (fw *FileWatcher) Start(ctx context.Context) error {
	fw.mu.Lock()
	if fw.state != component.StateInitialized {
		fw.mu.Unlock()
		return errors.WrapInvalid(
			fmt.Errorf("invalid state: %s", fw.state),
			"FileWatcher", "Start", "component not initialized")
	}
	fw.state = component.StateStarted
	fw.startTime = time.Now()
	fw.mu.Unlock()

	fw.logger.Info("FileWatcher starting")

	// Watch for file system events
	go fw.watchLoop(ctx)

	fw.logger.Info("FileWatcher started")
	return nil
}

// Stop stops the file watcher
func (fw *FileWatcher) Stop(timeout time.Duration) error {
	_ = timeout // Synchronous cleanup operations (watcher.Close, timer.Stop) - no blocking ops

	fw.mu.Lock()
	defer fw.mu.Unlock()

	if fw.state != component.StateStarted {
		return nil // Already stopped
	}

	fw.logger.Info("FileWatcher stopping")

	// Close watcher
	if fw.watcher != nil {
		if err := fw.watcher.Close(); err != nil {
			fw.logger.Warn("Error closing watcher", "error", err)
		}
	}

	// Cancel any pending debounce timers
	fw.debounceMu.Lock()
	for _, timer := range fw.debounceMap {
		timer.Stop()
	}
	fw.debounceMap = make(map[string]*time.Timer)
	fw.debounceMu.Unlock()

	fw.state = component.StateStopped
	fw.logger.Info("FileWatcher stopped")

	return nil
}

// watchLoop processes file system events
func (fw *FileWatcher) watchLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			fw.logger.Info("Watch loop cancelled")
			return

		case event, ok := <-fw.watcher.Events:
			if !ok {
				fw.logger.Warn("Watcher events channel closed")
				return
			}

			fw.handleFSEvent(ctx, event)

		case err, ok := <-fw.watcher.Errors:
			if !ok {
				fw.logger.Warn("Watcher errors channel closed")
				return
			}

			fw.recordError(err)
			fw.logger.Error("File watcher error", "error", err)
		}
	}
}

// handleFSEvent processes a fsnotify event
func (fw *FileWatcher) handleFSEvent(ctx context.Context, event fsnotify.Event) {
	// Check if file matches patterns
	if !MatchesPattern(event.Name, fw.config.Patterns) {
		return
	}

	// Check if file should be ignored
	if len(fw.config.IgnorePatterns) > 0 && MatchesIgnorePattern(event.Name, fw.config.IgnorePatterns) {
		return
	}

	// Determine operation
	var operation string
	switch {
	case event.Has(fsnotify.Create):
		operation = OperationCreated
	case event.Has(fsnotify.Write):
		operation = OperationModified
	case event.Has(fsnotify.Remove):
		operation = OperationDeleted
	case event.Has(fsnotify.Rename):
		operation = OperationDeleted // Treat rename as deletion
	default:
		return // Ignore other events (chmod, etc.)
	}

	// Debounce events
	if fw.config.DebounceMs > 0 {
		fw.debounceEvent(ctx, event.Name, operation)
	} else {
		fw.emitFileEvent(ctx, event.Name, operation)
	}
}

// debounceEvent debounces rapid file changes
func (fw *FileWatcher) debounceEvent(ctx context.Context, path string, operation string) {
	fw.debounceMu.Lock()
	defer fw.debounceMu.Unlock()

	// Cancel existing timer for this path
	if timer, exists := fw.debounceMap[path]; exists {
		timer.Stop()
	}

	// Create new timer
	timer := time.AfterFunc(time.Duration(fw.config.DebounceMs)*time.Millisecond, func() {
		fw.emitFileEvent(ctx, path, operation)

		// Remove from debounce map
		fw.debounceMu.Lock()
		delete(fw.debounceMap, path)
		fw.debounceMu.Unlock()
	})

	fw.debounceMap[path] = timer
}

// emitFileEvent creates and publishes a file event
func (fw *FileWatcher) emitFileEvent(ctx context.Context, path string, operation string) {
	// Create file event
	fileEvent, err := NewFileEvent(path, operation)
	if err != nil {
		fw.logger.Error("Failed to create file event",
			"path", path,
			"operation", operation,
			"error", err)
		fw.recordError(err)
		return
	}

	// Marshal event to JSON
	eventData, err := json.Marshal(fileEvent)
	if err != nil {
		fw.logger.Error("Failed to marshal file event",
			"path", path,
			"error", err)
		fw.recordError(err)
		return
	}

	// Publish to each output port
	for _, port := range fw.config.Ports.Outputs {
		if err := fw.natsClient.Publish(ctx, port.Subject, eventData); err != nil {
			fw.logger.Error("Failed to publish file event",
				"path", path,
				"subject", port.Subject,
				"error", err)
			fw.recordError(err)
			continue
		}

		fw.mu.Lock()
		fw.msgCount++
		fw.lastActivity = time.Now()
		fw.mu.Unlock()

		fw.logger.Debug("File event published",
			"path", path,
			"operation", operation,
			"subject", port.Subject,
			"size", fileEvent.Size)
	}
}

// addSubdirectories recursively adds subdirectories to the watcher
func (fw *FileWatcher) addSubdirectories(root string) error {
	return filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() && path != root {
			// Check if directory should be ignored
			if len(fw.config.IgnorePatterns) > 0 && MatchesIgnorePattern(path, fw.config.IgnorePatterns) {
				return filepath.SkipDir
			}

			if err := fw.watcher.Add(path); err != nil {
				return errors.WrapTransient(err, "FileWatcher", "addSubdirectories",
					fmt.Sprintf("add watch for directory %s", path))
			}

			fw.logger.Debug("Added subdirectory to watch", "path", path)
		}

		return nil
	})
}

// recordError records an error for health reporting
func (fw *FileWatcher) recordError(err error) {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	fw.errorCount++
	fw.lastError = err.Error()
	fw.healthy = false
}

// Discoverable interface implementation

// Meta returns component metadata including name, type, description, and version.
func (fw *FileWatcher) Meta() component.Metadata {
	return component.Metadata{
		Name:        "file_watcher",
		Type:        "input",
		Description: "Monitors filesystem directories for file changes",
		Version:     "1.0.0",
	}
}

// InputPorts returns the input ports that this component consumes from.
func (fw *FileWatcher) InputPorts() []component.Port {
	return []component.Port{} // No input ports for input component
}

// OutputPorts returns the output ports that this component produces to.
func (fw *FileWatcher) OutputPorts() []component.Port {
	ports := make([]component.Port, len(fw.config.Ports.Outputs))
	for i, output := range fw.config.Ports.Outputs {
		ports[i] = component.Port{
			Name:        output.Name,
			Direction:   component.DirectionOutput,
			Required:    true,
			Description: "File change events",
			Config: component.NATSPort{
				Subject: output.Subject,
			},
		}
	}
	return ports
}

// ConfigSchema returns the JSON schema for component configuration.
func (fw *FileWatcher) ConfigSchema() component.ConfigSchema {
	return component.ConfigSchema{
		Properties: map[string]component.PropertySchema{
			"watch_paths": {
				Type:        "array",
				Description: "Directories to monitor for file changes",
			},
			"patterns": {
				Type:        "array",
				Description: "Glob patterns to match files (e.g., *.md)",
			},
			"ignore_patterns": {
				Type:        "array",
				Description: "Glob patterns to ignore (e.g., *.backup)",
			},
			"poll_interval": {
				Type:        "string",
				Description: "Polling interval (e.g., 5s)",
				Default:     "5s",
			},
			"debounce_ms": {
				Type:        "int",
				Description: "Milliseconds to debounce rapid changes",
				Default:     500,
			},
			"recursive": {
				Type:        "bool",
				Description: "Watch subdirectories recursively",
				Default:     true,
			},
		},
		Required: []string{"watch_paths", "patterns"},
	}
}

// Health returns the current health status of the component.
func (fw *FileWatcher) Health() component.HealthStatus {
	fw.mu.RLock()
	defer fw.mu.RUnlock()

	var uptime time.Duration
	if !fw.startTime.IsZero() {
		uptime = time.Since(fw.startTime)
	}

	return component.HealthStatus{
		Healthy:    fw.healthy,
		LastCheck:  time.Now(),
		ErrorCount: fw.errorCount,
		LastError:  fw.lastError,
		Uptime:     uptime,
	}
}

// DataFlow returns metrics about message throughput and processing rates.
func (fw *FileWatcher) DataFlow() component.FlowMetrics {
	fw.mu.RLock()
	defer fw.mu.RUnlock()

	var mps float64
	if !fw.startTime.IsZero() {
		elapsed := time.Since(fw.startTime).Seconds()
		if elapsed > 0 {
			mps = float64(fw.msgCount) / elapsed
		}
	}

	return component.FlowMetrics{
		MessagesPerSecond: mps,
		BytesPerSecond:    0, // Not tracked for file watcher
		ErrorRate:         0, // Could calculate from errorCount
		LastActivity:      fw.lastActivity,
	}
}

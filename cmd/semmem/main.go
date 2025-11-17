// Package main implements the entry point for the SemMem application.
// SemMem (Semantic Memory) is a self-referencing development memory system
// built on SemStreams that creates a living knowledge graph of specifications,
// issues, code context, decisions, and community conversations.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/c360/semmem/componentregistry"
	"github.com/c360/semstreams/component"
	semstreamsregistry "github.com/c360/semstreams/componentregistry"
	"github.com/c360/semstreams/config"
	"github.com/c360/semstreams/metric"
	"github.com/c360/semstreams/natsclient"
	"github.com/c360/semstreams/service"
	"github.com/c360/semstreams/types"
)

// Application version and build information.
const (
	Version   = "0.1.0-alpha"
	BuildTime = "dev"
	appName   = "semmem"
)

func main() {
	// Add panic recovery
	defer func() {
		if r := recover(); r != nil {
			buf := make([]byte, 4096)
			n := runtime.Stack(buf, false)
			fmt.Fprintf(os.Stderr, "PANIC: %v\nStack trace:\n%s\n", r, string(buf[:n]))
			os.Exit(2)
		}
	}()

	// Run application with proper error handling
	if err := run(); err != nil {
		slog.Error("Application failed", "error", err, "exit_code", 1)
		os.Exit(1)
	}
}

func run() error {
	// Parse flags
	cliCfg := parseFlags()
	if err := validateFlags(cliCfg); err != nil {
		return fmt.Errorf("invalid flags: %w", err)
	}

	// Handle special flags
	if cliCfg.ShowVersion {
		fmt.Printf("%s version %s\n", appName, Version)
		return nil
	}
	if cliCfg.ShowHelp {
		printHelp()
		return nil
	}

	// Setup structured logging
	logger := setupLogger(cliCfg.LogLevel, cliCfg.LogFormat)
	slog.SetDefault(logger)

	slog.Info("Starting SemMem (Semantic Memory for Development Context)",
		"version", Version,
		"build_time", BuildTime,
		"config_path", cliCfg.ConfigPath,
		"mcp_mode", cliCfg.MCPMode)

	// Load configuration
	cfg, err := loadConfig(cliCfg.ConfigPath)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}

	if cliCfg.Validate {
		slog.Info("Configuration is valid")
		return nil
	}

	// Create root context
	ctx := context.Background()

	// Create core dependencies
	natsClient, metricsRegistry, platform, err := createCoreDependencies(cfg)
	if err != nil {
		return fmt.Errorf("create dependencies: %w", err)
	}

	// Connect to NATS
	slog.Info("Connecting to NATS")
	if err := natsClient.Connect(ctx); err != nil {
		return fmt.Errorf("connect to NATS: %w", err)
	}
	defer natsClient.Close(ctx)

	// Wait for NATS connection
	connCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := natsClient.WaitForConnection(connCtx); err != nil {
		return fmt.Errorf("NATS connection timeout: %w", err)
	}

	// Create ConfigManager after NATS connection
	slog.Info("Creating ConfigManager")
	configManager, err := config.NewConfigManager(cfg, natsClient, logger)
	if err != nil {
		return fmt.Errorf("create config manager: %w", err)
	}

	// Start ConfigManager watching
	if err := configManager.Start(ctx); err != nil {
		return fmt.Errorf("start config manager: %w", err)
	}
	defer configManager.Stop(5 * time.Second)

	// Create component registry and populate it
	componentRegistry := component.NewRegistry()

	// Register SemStreams core components (GraphProcessor, IndexEngine, ObjectStore, etc.)
	slog.Debug("Registering SemStreams core components")
	if err := semstreamsregistry.Register(componentRegistry); err != nil {
		return fmt.Errorf("register semstreams components: %w", err)
	}

	// Register SemMem-specific components
	slog.Debug("Registering SemMem components")
	if err := componentregistry.Register(componentRegistry); err != nil {
		return fmt.Errorf("register semmem components: %w", err)
	}

	// Debug: List registered factories
	factories := componentRegistry.ListFactories()
	slog.Info("component factories registered",
		"count", len(factories),
		"factories", factories)

	// Create service registry and populate it
	serviceRegistry := service.NewServiceRegistry()
	if err := service.RegisterAll(serviceRegistry); err != nil {
		return fmt.Errorf("register services: %w", err)
	}

	// Create ServiceManager with the populated registry
	manager := service.NewServiceManager(serviceRegistry)

	// Always ensure Services map exists
	if cfg.Services == nil {
		cfg.Services = make(types.ServiceConfigs)
	}

	// Add service-manager config if not present (for HTTP API/GraphQL)
	if _, exists := cfg.Services["service-manager"]; !exists {
		slog.Debug("Adding default service-manager config")
		defaultConfig := map[string]any{
			"http_port":  8080,
			"swagger_ui": true,
			"server_info": map[string]string{
				"title":       "SemMem API",
				"description": "Semantic Memory - Development Context Knowledge Graph",
				"version":     Version,
			},
		}
		defaultConfigJSON, _ := json.Marshal(defaultConfig)
		cfg.Services["service-manager"] = types.ServiceConfig{
			Name:    "service-manager",
			Enabled: true,
			Config:  defaultConfigJSON,
		}
		slog.Debug("Service-manager config added", "enabled", true)
	}

	// Create service dependencies
	svcDeps := &service.Dependencies{
		NATSClient:        natsClient,
		MetricsRegistry:   metricsRegistry,
		Logger:            logger,
		Platform:          platform,
		Manager:           configManager,
		ComponentRegistry: componentRegistry,
	}

	// Configure ServiceManager directly
	slog.Debug("Configuring ServiceManager")
	if err := manager.ConfigureFromServices(cfg.Services, svcDeps); err != nil {
		return fmt.Errorf("configure service manager: %w", err)
	}

	// Create all services uniformly from config
	slog.Debug("Creating services from config", "count", len(cfg.Services))
	for name, svcConfig := range cfg.Services {
		// Skip service-manager - it's configured directly
		if name == "service-manager" {
			slog.Debug("Skipping service-manager (configured directly)")
			continue
		}

		slog.Debug("Processing service config",
			"key", name,
			"name", svcConfig.Name,
			"enabled", svcConfig.Enabled)

		// Check if service is enabled
		if !svcConfig.Enabled {
			slog.Info("Service disabled in config", "name", name)
			continue
		}

		if manager.HasConstructor(name) {
			slog.Debug("Creating service", "name", name, "has_constructor", true)
			_, err := manager.CreateService(name, svcConfig.Config, svcDeps)
			if err != nil {
				return fmt.Errorf("create service %s: %w", name, err)
			}

			slog.Info("Created service", "name", name, "config_name", svcConfig.Name)
		} else {
			slog.Warn("Service configured but not registered",
				"key", name,
				"available_constructors", manager.ListConstructors())
		}
	}

	// Setup signal handling
	slog.Debug("Setting up signal handling")
	signalCtx, signalCancel := signal.NotifyContext(ctx,
		syscall.SIGINT, syscall.SIGTERM)
	defer signalCancel()

	// Start all services
	slog.Info("Starting all services")
	if err := manager.StartAll(signalCtx); err != nil {
		return fmt.Errorf("start services: %w", err)
	}

	slog.Info("SemMem started successfully (semantic memory active)")

	// Wait for shutdown signal
	<-signalCtx.Done()
	slog.Info("Received shutdown signal")

	// Graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.Background(), cliCfg.ShutdownTimeout)
	defer shutdownCancel()

	if err := shutdown(shutdownCtx, manager, cliCfg.ShutdownTimeout); err != nil {
		return fmt.Errorf("graceful shutdown failed: %w", err)
	}

	slog.Info("SemMem shutdown complete")
	return nil
}

// createCoreDependencies creates the core dependencies needed by services
func createCoreDependencies(cfg *config.Config) (*natsclient.Client, *metric.MetricsRegistry, types.PlatformMeta, error) {
	// Create NATS client
	natsURL := "nats://localhost:4222"

	// Environment variable override takes precedence
	if envURL := os.Getenv("SEMMEM_NATS_URLS"); envURL != "" {
		natsURL = envURL
	} else if len(cfg.NATS.URLs) > 0 {
		natsURL = cfg.NATS.URLs[0]
	}

	natsClient, err := natsclient.NewClient(natsURL)
	if err != nil {
		return nil, nil, types.PlatformMeta{}, fmt.Errorf("create NATS client: %w", err)
	}

	// Create metrics registry
	metricsRegistry := metric.NewMetricsRegistry()

	// Extract platform identity (prefer instance_id for federation)
	platformID := cfg.Platform.InstanceID
	if platformID == "" {
		platformID = cfg.Platform.ID
	}

	platform := types.PlatformMeta{
		Org:      cfg.Platform.Org,
		Platform: platformID,
	}

	slog.Info("Platform identity configured",
		"org", platform.Org,
		"platform", platform.Platform,
		"environment", cfg.Platform.Environment)

	return natsClient, metricsRegistry, platform, nil
}

// shutdown performs graceful shutdown of all services
func shutdown(ctx context.Context, manager *service.Manager, timeout time.Duration) error {
	// Calculate timeout from context
	if deadline, ok := ctx.Deadline(); ok {
		remaining := time.Until(deadline)
		if remaining < timeout {
			timeout = remaining
		}
	}

	// Stop all services in reverse order
	if err := manager.StopAll(timeout); err != nil {
		slog.Error("Error stopping services", "error", err)
		return err
	}

	return nil
}

// printHelp prints help information
func printHelp() {
	printDetailedHelp()
}

// loadConfig loads configuration from the specified file path
func loadConfig(path string) (*config.Config, error) {
	loader := config.NewLoader()
	cfg, err := loader.LoadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}
	return cfg, nil
}

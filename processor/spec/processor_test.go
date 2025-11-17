package spec

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/c360/semstreams/natsclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNewProcessor_Success tests successful processor creation
func TestNewProcessor_Success(t *testing.T) {
	cfg := Config{
		Ports: PortsConfig{
			Inputs: []InputPort{
				{Name: "file_events", Subject: "semmem.file_events"},
			},
			Outputs: []OutputPort{
				{Name: "entities", Subject: "semmem.entities.docs"},
			},
		},
	}

	// Create NATS client (mock - empty client for unit test)
	natsClient := &natsclient.Client{}

	deps := ComponentDependencies{
		NATSClient: natsClient,
		Logger:     slog.Default(),
	}

	p, err := NewProcessor(cfg, deps)
	require.NoError(t, err)
	require.NotNil(t, p)

	// Verify initial state
	p.mu.RLock()
	state := p.state
	healthy := p.healthy
	errorCount := p.errorCount
	p.mu.RUnlock()

	assert.Equal(t, "created", state.String())
	assert.True(t, healthy)
	assert.Equal(t, 0, errorCount)
}

// TestNewProcessor_InvalidConfig tests processor creation with invalid config
func TestNewProcessor_InvalidConfig(t *testing.T) {
	cfg := Config{
		// Missing required Ports
	}

	natsClient := &natsclient.Client{}

	deps := ComponentDependencies{
		NATSClient: natsClient,
		Logger:     slog.Default(),
	}

	p, err := NewProcessor(cfg, deps)
	require.Error(t, err)
	require.Nil(t, p)
}

// TestNewProcessor_NilNATSClient tests that nil NATS client returns fatal error
func TestNewProcessor_NilNATSClient(t *testing.T) {
	cfg := Config{
		Ports: PortsConfig{
			Inputs: []InputPort{
				{Name: "file_events", Subject: "semmem.file_events"},
			},
			Outputs: []OutputPort{
				{Name: "entities", Subject: "semmem.entities.docs"},
			},
		},
	}

	deps := ComponentDependencies{
		NATSClient: nil, // nil client
		Logger:     slog.Default(),
	}

	p, err := NewProcessor(cfg, deps)
	require.Error(t, err)
	require.Nil(t, p)
	assert.Contains(t, err.Error(), "NATS client required")
}

// TestProcessor_Lifecycle tests the component lifecycle (Initialize -> Start -> Stop)
func TestProcessor_Lifecycle(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// Setup embedded NATS
	tc := natsclient.NewTestClient(t)
	defer tc.Client.Close(context.Background())

	cfg := Config{
		Ports: PortsConfig{
			Inputs: []InputPort{
				{Name: "file_events", Subject: "test.file_events"},
			},
			Outputs: []OutputPort{
				{Name: "entities", Subject: "test.entities.docs"},
			},
		},
	}

	deps := ComponentDependencies{
		NATSClient: tc.Client,
		Logger:     slog.Default(),
	}

	p, err := NewProcessor(cfg, deps)
	require.NoError(t, err)

	// Test Initialize
	err = p.Initialize()
	require.NoError(t, err)

	p.mu.RLock()
	assert.Equal(t, "initialized", p.state.String())
	p.mu.RUnlock()

	// Test Start
	ctx := context.Background()
	err = p.Start(ctx)
	require.NoError(t, err)

	p.mu.RLock()
	assert.Equal(t, "started", p.state.String())
	p.mu.RUnlock()

	// Give it a moment to subscribe
	time.Sleep(100 * time.Millisecond)

	// Test Stop
	err = p.Stop(1 * time.Second)
	require.NoError(t, err)

	p.mu.RLock()
	assert.Equal(t, "stopped", p.state.String())
	p.mu.RUnlock()
}

// TestProcessor_InvalidLifecycle tests invalid lifecycle transitions
func TestProcessor_InvalidLifecycle(t *testing.T) {
	cfg := Config{
		Ports: PortsConfig{
			Inputs: []InputPort{
				{Name: "file_events", Subject: "test.file_events"},
			},
			Outputs: []OutputPort{
				{Name: "entities", Subject: "test.entities.docs"},
			},
		},
	}

	natsClient := &natsclient.Client{}
	deps := ComponentDependencies{
		NATSClient: natsClient,
		Logger:     slog.Default(),
	}

	p, err := NewProcessor(cfg, deps)
	require.NoError(t, err)

	// Cannot Start before Initialize
	err = p.Start(context.Background())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not initialized")

	// Initialize twice should fail
	err = p.Initialize()
	require.NoError(t, err)

	err = p.Initialize()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "already initialized")
}

// TestProcessor_Health tests health reporting
func TestProcessor_Health(t *testing.T) {
	cfg := Config{
		Ports: PortsConfig{
			Inputs: []InputPort{
				{Name: "file_events", Subject: "test.file_events"},
			},
			Outputs: []OutputPort{
				{Name: "entities", Subject: "test.entities.docs"},
			},
		},
	}

	natsClient := &natsclient.Client{}
	deps := ComponentDependencies{
		NATSClient: natsClient,
		Logger:     slog.Default(),
	}

	p, err := NewProcessor(cfg, deps)
	require.NoError(t, err)

	// Initial health
	health := p.Health()
	assert.True(t, health.Healthy)
	assert.Equal(t, 0, health.ErrorCount)
	assert.Empty(t, health.LastError)

	// Simulate error
	p.recordError(assert.AnError)

	health = p.Health()
	assert.False(t, health.Healthy)
	assert.Equal(t, 1, health.ErrorCount)
	assert.NotEmpty(t, health.LastError)
}

// TestProcessor_Metadata tests component metadata
func TestProcessor_Metadata(t *testing.T) {
	cfg := Config{
		Ports: PortsConfig{
			Inputs: []InputPort{
				{Name: "file_events", Subject: "test.file_events"},
			},
			Outputs: []OutputPort{
				{Name: "entities", Subject: "test.entities.docs"},
			},
		},
	}

	natsClient := &natsclient.Client{}
	deps := ComponentDependencies{
		NATSClient: natsClient,
		Logger:     slog.Default(),
	}

	p, err := NewProcessor(cfg, deps)
	require.NoError(t, err)

	meta := p.Meta()
	assert.Equal(t, "spec", meta.Name)
	assert.Equal(t, "processor", meta.Type)
	assert.NotEmpty(t, meta.Description)
	assert.NotEmpty(t, meta.Version)
}

// TestProcessor_Ports tests input/output port configuration
func TestProcessor_Ports(t *testing.T) {
	cfg := Config{
		Ports: PortsConfig{
			Inputs: []InputPort{
				{Name: "file_events", Subject: "test.file_events"},
			},
			Outputs: []OutputPort{
				{Name: "entities", Subject: "test.entities.docs"},
			},
		},
	}

	natsClient := &natsclient.Client{}
	deps := ComponentDependencies{
		NATSClient: natsClient,
		Logger:     slog.Default(),
	}

	p, err := NewProcessor(cfg, deps)
	require.NoError(t, err)

	// Test input ports
	inputs := p.InputPorts()
	assert.Len(t, inputs, 1)
	assert.Equal(t, "file_events", inputs[0].Name)

	// Test output ports
	outputs := p.OutputPorts()
	assert.Len(t, outputs, 1)
	assert.Equal(t, "entities", outputs[0].Name)
}

// TestProcessor_DataFlow tests flow metrics
func TestProcessor_DataFlow(t *testing.T) {
	cfg := Config{
		Ports: PortsConfig{
			Inputs: []InputPort{
				{Name: "file_events", Subject: "test.file_events"},
			},
			Outputs: []OutputPort{
				{Name: "entities", Subject: "test.entities.docs"},
			},
		},
	}

	natsClient := &natsclient.Client{}
	deps := ComponentDependencies{
		NATSClient: natsClient,
		Logger:     slog.Default(),
	}

	p, err := NewProcessor(cfg, deps)
	require.NoError(t, err)

	// Initial flow metrics
	flow := p.DataFlow()
	assert.Equal(t, float64(0), flow.MessagesPerSecond)

	// Simulate processing messages
	p.mu.Lock()
	p.startTime = time.Now().Add(-1 * time.Second)
	p.msgCount = 10
	p.mu.Unlock()

	flow = p.DataFlow()
	assert.Greater(t, flow.MessagesPerSecond, float64(0))
}

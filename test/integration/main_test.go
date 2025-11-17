// Package integration provides end-to-end integration tests for SemMem Phase 1.
//
// These tests verify the complete workflow from file changes through entity
// creation to GraphQL queries.
package integration

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	discussionprocessor "github.com/c360/semmem/processor/discussion"
	issueprocessor "github.com/c360/semmem/processor/issue"
	prprocessor "github.com/c360/semmem/processor/pr"
	"github.com/c360/semstreams/natsclient"
	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// testEnv holds the shared test environment
type testEnv struct {
	ctx          context.Context
	natsClient   *natsclient.Client
	natsURL      string
	testDir      string
	specsDir     string
	docsDir      string
	natsContainer testcontainers.Container
}

// setupTestEnv creates the test environment with NATS and temp directories
func setupTestEnv(t *testing.T) *testEnv {
	t.Helper()

	ctx := context.Background()

	// Start NATS container
	req := testcontainers.ContainerRequest{
		Image:        "nats:2.10-alpine",
		ExposedPorts: []string{"4222/tcp"},
		WaitingFor:   wait.ForLog("Server is ready"),
		Cmd:          []string{"-js"},
	}

	natsContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	require.NoError(t, err)

	// Get NATS connection info
	host, err := natsContainer.Host(ctx)
	require.NoError(t, err)

	port, err := natsContainer.MappedPort(ctx, "4222")
	require.NoError(t, err)

	natsURL := "nats://" + host + ":" + port.Port()

	// Create NATS client
	natsClient, err := natsclient.NewClient(natsURL)
	require.NoError(t, err)

	// Connect to NATS
	err = natsClient.Connect(ctx)
	require.NoError(t, err)

	// Wait for connection
	connCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	err = natsClient.WaitForConnection(connCtx)
	require.NoError(t, err)

	// Create temp directories
	testDir := t.TempDir()
	specsDir := filepath.Join(testDir, "specs")
	docsDir := filepath.Join(testDir, "docs")

	require.NoError(t, os.MkdirAll(specsDir, 0755))
	require.NoError(t, os.MkdirAll(docsDir, 0755))

	return &testEnv{
		ctx:           ctx,
		natsClient:    natsClient,
		natsURL:       natsURL,
		testDir:       testDir,
		specsDir:      specsDir,
		docsDir:       docsDir,
		natsContainer: natsContainer,
	}
}

// teardownTestEnv cleans up the test environment
func (env *testEnv) teardown(t *testing.T) {
	t.Helper()

	if env.natsClient != nil {
		env.natsClient.Close(env.ctx)
	}

	if env.natsContainer != nil {
		env.natsContainer.Terminate(env.ctx)
	}
}

// subscribeToSubject subscribes to a NATS subject and returns a channel of messages
func (env *testEnv) subscribeToSubject(t *testing.T, subject string) chan *nats.Msg {
	t.Helper()

	msgChan := make(chan *nats.Msg, 100)

	sub, err := env.natsClient.GetConnection().Subscribe(subject, func(msg *nats.Msg) {
		select {
		case msgChan <- msg:
		case <-time.After(time.Second):
			t.Logf("Warning: message channel full for subject %s", subject)
		}
	})
	require.NoError(t, err)

	t.Cleanup(func() {
		sub.Unsubscribe()
		close(msgChan)
	})

	return msgChan
}

// waitForMessage waits for a message on the channel with timeout
func waitForMessage(t *testing.T, msgChan chan *nats.Msg, timeout time.Duration) *nats.Msg {
	t.Helper()

	select {
	case msg := <-msgChan:
		return msg
	case <-time.After(timeout):
		t.Fatal("timeout waiting for message")
		return nil
	}
}

// writeSpecFile writes a spec file to the test specs directory
func (env *testEnv) writeSpecFile(t *testing.T, filename, content string) string {
	t.Helper()

	path := filepath.Join(env.specsDir, filename)
	err := os.WriteFile(path, []byte(content), 0644)
	require.NoError(t, err)

	return path
}

// writeDocFile writes a doc file to the test docs directory
func (env *testEnv) writeDocFile(t *testing.T, relativePath, content string) string {
	t.Helper()

	path := filepath.Join(env.docsDir, relativePath)
	dir := filepath.Dir(path)

	err := os.MkdirAll(dir, 0755)
	require.NoError(t, err)

	err = os.WriteFile(path, []byte(content), 0644)
	require.NoError(t, err)

	return path
}

// Processor lifecycle helpers for GitHub workflow tests

// startIssueProcessor starts the IssueProcessor in a goroutine
func (env *testEnv) startIssueProcessor(t *testing.T, inputSubject, outputSubject string) {
	t.Helper()

	config := &issueprocessor.ProcessorConfig{
		InputSubject:  inputSubject,
		OutputSubject: outputSubject,
	}

	deps := issueprocessor.ComponentDependencies{
		NATSClient: env.natsClient,
		Logger:     nil, // Use default logger
	}

	processor := issueprocessor.NewProcessor(config, deps)
	require.NotNil(t, processor)

	err := processor.Initialize(env.ctx)
	require.NoError(t, err)

	// Start processor in goroutine
	go func() {
		_ = processor.Start(env.ctx)
	}()

	// Give processor time to start and subscribe
	time.Sleep(100 * time.Millisecond)

	t.Cleanup(func() {
		processor.Stop(env.ctx)
	})
}

// startDiscussionProcessor starts the DiscussionProcessor in a goroutine
func (env *testEnv) startDiscussionProcessor(t *testing.T, inputSubject, outputSubject string) {
	t.Helper()

	config := &discussionprocessor.ProcessorConfig{
		InputSubject:  inputSubject,
		OutputSubject: outputSubject,
	}

	deps := discussionprocessor.ComponentDependencies{
		NATSClient: env.natsClient,
		Logger:     nil,
	}

	processor := discussionprocessor.NewProcessor(config, deps)
	require.NotNil(t, processor)

	err := processor.Initialize(env.ctx)
	require.NoError(t, err)

	go func() {
		_ = processor.Start(env.ctx)
	}()

	time.Sleep(100 * time.Millisecond)

	t.Cleanup(func() {
		processor.Stop(env.ctx)
	})
}

// startPRProcessor starts the PRProcessor in a goroutine
func (env *testEnv) startPRProcessor(t *testing.T, inputSubject, outputSubject string) {
	t.Helper()

	config := &prprocessor.ProcessorConfig{
		InputSubject:  inputSubject,
		OutputSubject: outputSubject,
	}

	deps := prprocessor.ComponentDependencies{
		NATSClient: env.natsClient,
		Logger:     nil,
	}

	processor := prprocessor.NewProcessor(config, deps)
	require.NotNil(t, processor)

	err := processor.Initialize(env.ctx)
	require.NoError(t, err)

	go func() {
		_ = processor.Start(env.ctx)
	}()

	time.Sleep(100 * time.Millisecond)

	t.Cleanup(func() {
		processor.Stop(env.ctx)
	})
}

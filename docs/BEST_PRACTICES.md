# SemMem Best Practices

**Audience**: Developers contributing to SemMem
**Scope**: Coding patterns, component design, testing strategies
**Last Updated**: 2025-11-12

## Component Design

### Entity-Processor-Graph Pattern

SemMem follows a consistent architecture for all data flows:

```
Input → Processor → GraphProcessor
(events)  (parse)    (store graph)
```

**Example**: Issue processing

```go
// 1. Input: FileWatcher or GitHubSync emits event
natsClient.Publish("github.issues.new", issueData)

// 2. Processor: IssueProcessor parses and extracts
type IssueProcessor struct {
    config     *ProcessorConfig
    natsClient *natsclient.Client
}

func (p *IssueProcessor) handleIssue(msg *nats.Msg) {
    // Parse issue entity
    var issue entity.IssueEntity
    json.Unmarshal(msg.Data, &issue)

    // Extract relationships
    relationships := p.ExtractReferences(&issue)

    // Publish to graph
    for _, rel := range relationships {
        p.natsClient.Publish("semmem.graph.add_edge", rel)
    }
}

// 3. GraphProcessor: Stores in semantic graph
// (Handled by semstreams core)
```

**Key Principles**:
- **Single Responsibility**: Each processor handles one entity type
- **Event-Driven**: Components communicate via NATS, not direct calls
- **Stateless**: Processors don't maintain state between messages
- **Idempotent**: Reprocessing same message produces same result

### Component Lifecycle

All components implement the standard lifecycle:

```go
// 1. Creation
processor := NewProcessor(config, deps)

// 2. Initialization (setup, validate config)
err := processor.Initialize(ctx)

// 3. Start (begin processing, blocks)
go func() {
    err := processor.Start(ctx)
}()

// 4. Stop (graceful shutdown with timeout)
err = processor.Stop(ctx)
```

**Rules**:
- `Initialize()` must be called before `Start()`
- `Start()` blocks until context cancellation or `Stop()`
- `Stop()` must respect context timeout
- All goroutines must be cleaned up on Stop()

### Configuration

Use struct-based configuration with JSON tags:

```go
type ProcessorConfig struct {
    InputSubject  string `json:"input_subject"`
    OutputSubject string `json:"output_subject"`

    // Feature flags
    DetectSpecRefs  bool `json:"detect_spec_refs"`
    DetectIssueRefs bool `json:"detect_issue_refs"`
}

// Validate method
func (c *ProcessorConfig) Validate() error {
    if c.InputSubject == "" {
        return fmt.Errorf("input_subject required")
    }
    return nil
}
```

**Best Practices**:
- Always provide `Validate()` method
- Use JSON tags for config file parsing
- Set sensible defaults in constructor
- Document all config fields

## Error Handling

### Error Classification

SemMem uses semantic error classification from `semstreams/errors`:

```go
import "github.com/c360/semstreams/errors"

// Fatal: Programming errors (nil pointer, invalid state)
return errors.WrapFatal(err, "Component", "Method", "action")

// Transient: Temporary failures (network, timeout)
return errors.WrapTransient(err, "Component", "Method", "action")

// Invalid: Bad input/config
return errors.WrapInvalid(err, "Component", "Method", "action")
```

**When to Use Each**:

**WrapFatal** - Program bugs:
```go
if processor == nil {
    return errors.WrapFatal(
        fmt.Errorf("nil processor"),
        "Manager", "Start", "validate processor")
}
```

**WrapTransient** - Retry-able failures:
```go
if err := natsClient.Publish(subject, data); err != nil {
    return errors.WrapTransient(err,
        "Processor", "handleIssue", "publish to NATS")
}
```

**WrapInvalid** - Bad user input:
```go
if config.InputSubject == "" {
    return errors.WrapInvalid(
        fmt.Errorf("empty input subject"),
        "Processor", "Validate", "check config")
}
```

### Error Detection (Go 1.13+)

**Use `errors.As()` and `errors.Is()`, not type assertions**:

```go
// ✅ CORRECT: Unwraps error chains
var validationErr *ValidationError
if errors.As(err, &validationErr) {
    // Handle validation error
}

// ❌ WRONG: Only matches exact types
if validationErr, ok := err.(*ValidationError); ok {
    // Fails with wrapped errors!
}
```

**Why?** Error wrapping creates chains. Type assertions only check the outer error.

## Testing Patterns

### Use Real Dependencies

**Philosophy**: Test what ships to production.

```go
// ✅ CORRECT: Real NATS with testcontainers
func TestIssueProcessor_Integration(t *testing.T) {
    if testing.Short() {
        t.Skip("integration test")
    }

    natsClient := test.GetSharedNATSClient(t)
    // Test actual behavior
}

// ❌ WRONG: Mock-based testing
func TestIssueProcessor(t *testing.T) {
    mockNATS := &MockNATSClient{}
    // Tests mock behavior, not real behavior
}
```

**Why no mocks?**
- Mocks test mock behavior, not real behavior
- Mocks break when implementation changes (false positives)
- Testcontainers provide real dependencies
- Integration bugs are caught early

### Test Structure

Follow Arrange-Act-Assert:

```go
func TestIssueProcessor_ExtractReferences(t *testing.T) {
    // Arrange: Set up test data
    issue := &entity.IssueEntity{
        Body: "Implements spec: auth.md, fixes #42",
    }
    processor := NewProcessor(config, deps)

    // Act: Execute behavior
    relationships := processor.ExtractReferences(issue)

    // Assert: Verify expectations
    require.Len(t, relationships, 2)
    assert.Equal(t, "implements", relationships[0].Predicate)
    assert.Equal(t, "org.semmem.specs.auth.md", relationships[0].Object)
}
```

### Integration Test Pattern

```go
func TestIssueProcessor_Integration(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping integration test")
    }

    // Setup: Real NATS with testcontainers
    env := setupTestEnv(t)
    defer env.teardown(t)

    // Start processor
    processor := NewProcessor(config, ComponentDependencies{
        NATSClient: env.natsClient,
    })
    processor.Initialize(env.ctx)

    go func() {
        processor.Start(env.ctx)
    }()
    defer processor.Stop(env.ctx)

    // Subscribe to output
    outputChan := env.subscribeToSubject(t, "test.relationships.output")

    // Publish input
    env.natsClient.Publish("test.issues.input", issueData)

    // Collect results with timeout
    timeout := time.After(2 * time.Second)
    select {
    case msg := <-outputChan:
        // Verify message
    case <-timeout:
        t.Fatal("timeout waiting for result")
    }
}
```

### Avoid Sleeps in Tests

**Use explicit synchronization**, not arbitrary waits:

```go
// ❌ WRONG: Arbitrary sleep
time.Sleep(100 * time.Millisecond)
// Hope processor is ready...

// ✅ CORRECT: Explicit wait mechanism
select {
case msg := <-outputChan:
    // Got result
case <-time.After(2 * time.Second):
    t.Fatal("timeout")
}
```

### Test Fixtures

Use realistic fixtures from real APIs:

```go
// test/fixtures/github/issue_with_spec_refs.json
{
  "number": 42,
  "title": "Implement JWT authentication",
  "body": "Implements spec: docs/specs/auth.md\n\nFixes #41",
  "state": "open",
  "user": {
    "login": "developer1"
  }
}

// Load in test
issue := githubtest.LoadIssueFixture(t, "issue_with_spec_refs.json")
```

**Benefits**:
- Tests validate actual API response formats
- Edge cases (null fields, unexpected values) are tested
- Breaking changes in external APIs are detected

## NATS Message Patterns

### Subject Naming

Follow hierarchical naming:

```
semmem.<domain>.<event_type>.<entity_type>
```

Examples:
```
semmem.entities.spec.auth          # Spec entity created
semmem.entities.issue.42           # Issue entity created
semmem.graph.add_edge              # Add edge to graph
semmem.graph.add_node              # Add node to graph
semmem.file_events.specs           # File changed in specs/
```

### Message Structure

Use consistent JSON structure:

```go
// Entity message
type EntityMessage struct {
    EntityID   string                 `json:"entity_id"`
    Type       string                 `json:"type"`
    Properties map[string]interface{} `json:"properties"`
    Timestamp  int64                  `json:"timestamp"`
}

// Relationship message
type RelationshipMessage struct {
    Subject   string `json:"subject"`
    Predicate string `json:"predicate"`
    Object    string `json:"object"`
    Timestamp int64  `json:"timestamp"`
}
```

### Publishing

Always check errors:

```go
data, err := json.Marshal(entity)
if err != nil {
    return errors.WrapFatal(err, "Processor", "handleIssue", "marshal entity")
}

if err := conn.Publish(outputSubject, data); err != nil {
    return errors.WrapTransient(err, "Processor", "handleIssue", "publish to NATS")
}
```

### Subscribing

Use goroutines for async processing:

```go
sub, err := conn.Subscribe(inputSubject, func(msg *nats.Msg) {
    go p.handleMessage(msg) // Process in goroutine
})
if err != nil {
    return errors.WrapTransient(err, "Processor", "Start", "subscribe to NATS")
}

// Cleanup on Stop()
sub.Unsubscribe()
```

## Goroutine Management

### Always Provide Cancellation

```go
// ✅ CORRECT: Context-based cancellation
func (p *Processor) Start(ctx context.Context) error {
    done := make(chan struct{})
    defer close(done)

    go func() {
        select {
        case <-ctx.Done():
            // Context cancelled, cleanup
        case <-done:
            // Function completed, exit cleanly
        }
    }()

    // Do work...
    return nil
}

// ❌ WRONG: No cancellation mechanism
func (p *Processor) Start() error {
    go func() {
        for {
            // Runs forever, can't be stopped!
        }
    }()
}
```

### WaitGroup for Cleanup

```go
type Processor struct {
    wg     sync.WaitGroup
    stopCh chan struct{}
}

func (p *Processor) Start(ctx context.Context) error {
    p.wg.Add(1)
    go func() {
        defer p.wg.Done()
        // Work...
    }()

    <-p.stopCh
    return nil
}

func (p *Processor) Stop(ctx context.Context) error {
    close(p.stopCh)

    // Wait for goroutines with timeout
    done := make(chan struct{})
    go func() {
        p.wg.Wait()
        close(done)
    }()

    select {
    case <-done:
        return nil
    case <-ctx.Done():
        return ctx.Err()
    }
}
```

## Code Style

### Go Conventions

Follow standard Go conventions:
- **Formatting**: Use `gofmt` (automatic)
- **Names**: `lowerCamelCase` for private, `PascalCase` for exported
- **Functions**: Small, single-purpose
- **Interfaces**: Define at usage site, not implementation

### Documentation

**Document all exported types**:

```go
// Processor processes architectural decision records and creates
// entities in the semantic graph. It detects references to specs,
// issues, and other decisions, creating appropriate relationships.
//
// Processor implements the standard SemStreams component lifecycle
// (Initialize, Start, Stop) and communicates via NATS JetStream.
type Processor struct {
    // ...
}

// ExtractReferences parses the decision body text and extracts
// references to specs, issues, and other decisions. It returns
// a slice of Relationship structs that can be published to the
// graph processor.
func (p *Processor) ExtractReferences(decision *entity.DecisionEntity) []Relationship {
    // ...
}
```

### Prefer Explicit Over Clever

```go
// ✅ CORRECT: Clear and explicit
if len(relationships) > 0 {
    for _, rel := range relationships {
        p.publishRelationship(rel)
    }
}

// ❌ WRONG: Clever but unclear
len(relationships) > 0 && func() bool {
    for _, rel := range relationships {
        p.publishRelationship(rel)
    }
    return true
}()
```

## Logging

### Use Structured Logging (slog)

```go
import "log/slog"

// Prefer structured fields
logger.Info("Processing issue",
    "issue_number", issue.Number,
    "references", len(relationships),
    "duration_ms", duration.Milliseconds())

// Not unstructured strings
logger.Info(fmt.Sprintf("Processing issue %d with %d references",
    issue.Number, len(relationships)))
```

### Log Levels

```go
// DEBUG: Detailed diagnostic info
logger.Debug("Extracted reference", "pattern", "implements", "target", "auth.md")

// INFO: Normal operational events
logger.Info("Processor started", "input_subject", config.InputSubject)

// WARN: Recoverable issues
logger.Warn("Failed to publish relationship", "error", err, "retry", true)

// ERROR: Serious problems
logger.Error("Failed to parse issue entity", "error", err, "data_size", len(data))
```

### Context Fields

Add context to logger:

```go
// Create contextual logger
logger := slog.With(
    "component", "issue-processor",
    "instance_id", instanceID)

// All log calls include context
logger.Info("Starting processor") // Includes component and instance_id
```

## Performance

### Avoid Allocations in Hot Paths

```go
// ✅ CORRECT: Reuse slice capacity
relationships := make([]Relationship, 0, 10) // Pre-allocate
for _, match := range matches {
    relationships = append(relationships, createRelationship(match))
}

// ❌ WRONG: Repeated allocations
var relationships []Relationship
for _, match := range matches {
    relationships = append(relationships, createRelationship(match))
    // Triggers reallocation and copy
}
```

### Use sync.Pool for Temporary Objects

```go
var bufferPool = sync.Pool{
    New: func() interface{} {
        return new(bytes.Buffer)
    },
}

func processMessage(data []byte) {
    buf := bufferPool.Get().(*bytes.Buffer)
    defer func() {
        buf.Reset()
        bufferPool.Put(buf)
    }()

    // Use buffer...
}
```

### Compile Regex Patterns Once

```go
// ✅ CORRECT: Package-level compiled regex
var specRefRegex = regexp.MustCompile(`docs/specs/([\w-]+\.md)`)

func extractSpecRefs(body string) []string {
    matches := specRefRegex.FindAllStringSubmatch(body, -1)
    // ...
}

// ❌ WRONG: Compile on every call
func extractSpecRefs(body string) []string {
    regex := regexp.MustCompile(`docs/specs/([\w-]+\.md)`)
    matches := regex.FindAllStringSubmatch(body, -1)
    // ...
}
```

## Common Patterns

### Timeout Pattern

```go
func (p *Processor) processWithTimeout(ctx context.Context, data []byte) error {
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()

    resultCh := make(chan error, 1)
    go func() {
        resultCh <- p.process(data)
    }()

    select {
    case err := <-resultCh:
        return err
    case <-ctx.Done():
        return ctx.Err()
    }
}
```

### Retry Pattern

```go
func (p *Processor) publishWithRetry(subject string, data []byte) error {
    maxRetries := 3
    backoff := 100 * time.Millisecond

    for attempt := 0; attempt < maxRetries; attempt++ {
        if err := p.natsClient.Publish(subject, data); err == nil {
            return nil
        }

        if attempt < maxRetries-1 {
            time.Sleep(backoff)
            backoff *= 2 // Exponential backoff
        }
    }

    return fmt.Errorf("failed after %d attempts", maxRetries)
}
```

### Builder Pattern (Complex Config)

```go
type ProcessorBuilder struct {
    config *ProcessorConfig
    deps   ComponentDependencies
}

func NewBuilder() *ProcessorBuilder {
    return &ProcessorBuilder{
        config: &ProcessorConfig{
            // Defaults
            DetectSpecRefs:  true,
            DetectIssueRefs: true,
        },
    }
}

func (b *ProcessorBuilder) WithInputSubject(subject string) *ProcessorBuilder {
    b.config.InputSubject = subject
    return b
}

func (b *ProcessorBuilder) Build() (*Processor, error) {
    if err := b.config.Validate(); err != nil {
        return nil, err
    }
    return NewProcessor(b.config, b.deps), nil
}

// Usage
processor, err := NewBuilder().
    WithInputSubject("test.issues").
    WithOutputSubject("test.relationships").
    Build()
```

## Anti-Patterns

### ❌ Don't: Use Panics for Control Flow

```go
// ❌ WRONG
func parseIssue(data []byte) *entity.IssueEntity {
    var issue entity.IssueEntity
    if err := json.Unmarshal(data, &issue); err != nil {
        panic(err) // Crashes entire program
    }
    return &issue
}

// ✅ CORRECT
func parseIssue(data []byte) (*entity.IssueEntity, error) {
    var issue entity.IssueEntity
    if err := json.Unmarshal(data, &issue); err != nil {
        return nil, errors.WrapInvalid(err, "Parser", "parseIssue", "unmarshal JSON")
    }
    return &issue, nil
}
```

### ❌ Don't: Ignore Errors

```go
// ❌ WRONG
json.Marshal(entity) // Ignored error
conn.Publish(subject, data) // Ignored error

// ✅ CORRECT
data, err := json.Marshal(entity)
if err != nil {
    return errors.WrapFatal(err, "Processor", "handleIssue", "marshal entity")
}

if err := conn.Publish(subject, data); err != nil {
    return errors.WrapTransient(err, "Processor", "handleIssue", "publish message")
}
```

### ❌ Don't: Use Global State

```go
// ❌ WRONG
var globalNATSClient *natsclient.Client

func ProcessIssue(issue *entity.IssueEntity) {
    globalNATSClient.Publish("semmem.entities", data)
}

// ✅ CORRECT
type Processor struct {
    natsClient *natsclient.Client
}

func (p *Processor) ProcessIssue(issue *entity.IssueEntity) error {
    return p.natsClient.Publish("semmem.entities", data)
}
```

## Summary

**Core Principles**:
- Entity-Processor-Graph pattern
- Event-driven via NATS
- Real dependencies in tests
- Semantic error classification
- Explicit over clever
- Test what ships

**Key Patterns**:
- Struct-based configuration
- Context-based cancellation
- Testcontainers for integration tests
- Structured logging (slog)
- Error wrapping with context

**Avoid**:
- Mocks for internal components
- Global state
- Panics for control flow
- Ignoring errors
- Sleeps instead of synchronization

See [DEVELOPER_WORKFLOW.md](./DEVELOPER_WORKFLOW.md) for development cycle and [DESIGN_DECISIONS.md](./DESIGN_DECISIONS.md) for architecture rationale.

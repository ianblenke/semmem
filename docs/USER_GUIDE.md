# SemMem User Guide

**Audience**: Developers using SemMem in their projects
**Purpose**: How to install, configure, and use SemMem
**Last Updated**: 2025-11-12

## Who This Guide Is For

This guide is for **developers who want to USE SemMem** in their projects to:

- Track specifications and their relationships
- Monitor issues, PRs, and discussions from GitHub
- Query the semantic graph for traceability
- Integrate spec-kit workflows
- Access context via AI agents (Claude with MCP)

**Not covered here**: Contributing code to SemMem itself (see [CONTRIBUTING.md](./CONTRIBUTING.md))

## What You Get

SemMem provides:

- **Semantic issue tracking** with full traceability
- **Spec-driven workflow** support (spec-kit integration)
- **GraphQL API** for flexible queries
- **MCP server** for AI agent access (Claude, etc.)
- **Automatic relationship detection** (specs → issues → PRs → code)

## Prerequisites

- Docker and Docker Compose
- Go 1.25+ (if building from source)
- Git

Optional:

- Claude Desktop (for MCP integration)
- Spec-kit (for spec-driven development)

## Quick Start

### 1. Install SemMem

**Option A: Download Binary** (when available)

```bash
# Coming soon: Pre-built binaries
```

**Option B: Build from Source**

```bash
git clone https://github.com/c360/semstreams
cd semstreams/semmem
go build -o semmem ./cmd/semmem
sudo mv semmem /usr/local/bin/
```

### 2. Start Infrastructure

SemMem requires NATS and semembed:

```bash
# Clone repo
cd semstreams

# Start services
docker compose -f docker-compose.dev.yml up -d

# Verify running
curl http://localhost:8080/health  # semembed
```

### 3. Create Configuration

Create `semmem.json` in your project root:

```json
{
  "nats_url": "nats://localhost:4222",
  "components": [
    {
      "type": "filewatcher",
      "config": {
        "watch_paths": ["docs/specs", ".specify/specs"],
        "patterns": ["*.md"],
        "ignore_patterns": ["README.md", "**/archive/**"],
        "output_subject": "semmem.file_events.specs"
      }
    },
    {
      "type": "spec_processor",
      "config": {
        "input_subject": "semmem.file_events.specs",
        "output_subject": "semmem.entities.specs"
      }
    },
    {
      "type": "graphql",
      "config": {
        "http_port": 8091,
        "path": "/graphql",
        "playground": true
      }
    }
  ]
}
```

### 4. Start SemMem

```bash
semmem --config semmem.json
```

You should see:

```shell
INFO FileWatcher started watching docs/specs
INFO SpecProcessor started
INFO GraphQL server started on http://localhost:8091
```

### 5. Verify It Works

Open GraphQL Playground: <http://localhost:8091>

Try a query:

```graphql
query {
  specs {
    id
    title
    status
  }
}
```

## Configuration Guide

### FileWatcher (Monitor Files)

Watches filesystem for specification and documentation files:

```json
{
  "type": "filewatcher",
  "config": {
    "watch_paths": [
      "docs/specs",
      ".specify/specs",
      "docs/architecture"
    ],
    "patterns": ["*.md"],
    "ignore_patterns": [
      "README.md",
      "**/archive/**",
      "**/node_modules/**"
    ],
    "recursive": true,
    "debounce_ms": 500,
    "output_subject": "semmem.file_events.specs"
  }
}
```

**Fields**:

- `watch_paths`: Directories to monitor (relative or absolute)
- `patterns`: File patterns to include (e.g., `*.md`, `*.yaml`)
- `ignore_patterns`: Patterns to exclude
- `recursive`: Watch subdirectories (default: true)
- `debounce_ms`: Wait time after change (default: 500ms)

### SpecProcessor (Parse Specs)

Parses specification files and extracts metadata:

```json
{
  "type": "spec_processor",
  "config": {
    "input_subject": "semmem.file_events.specs",
    "output_subject": "semmem.entities.specs",
    "detect_spec_refs": true,
    "detect_issue_refs": true,
    "detect_discussion_refs": true
  }
}
```

**Fields**:

- `input_subject`: Where to receive file events
- `output_subject`: Where to publish entities
- `detect_spec_refs`: Extract references to other specs
- `detect_issue_refs`: Extract GitHub issue references (#123)
- `detect_discussion_refs`: Extract discussion references

### GraphQL Server (Query API)

Provides GraphQL API for queries:

```json
{
  "type": "graphql",
  "config": {
    "http_port": 8091,
    "path": "/graphql",
    "playground": true,
    "enable_subscriptions": false,
    "enable_introspection": true,
    "max_query_depth": 10,
    "max_query_complexity": 1000
  }
}
```

**Fields**:

- `http_port`: HTTP port (default: 8091)
- `path`: GraphQL endpoint path (default: /graphql)
- `playground`: Enable GraphQL Playground UI
- `enable_subscriptions`: Real-time updates via WebSocket
- `enable_introspection`: Schema introspection (for tooling)

### MCP Server (AI Agent Access)

Provides MCP tools for Claude and other AI agents:

```json
{
  "type": "mcp",
  "config": {
    "transport": "stdio",
    "graphql_url": "http://localhost:8091/graphql",
    "cache_ttl": "5m",
    "enable_semantic_search": true,
    "max_search_results": 50
  }
}
```

**Fields**:

- `transport`: "stdio" for Claude Desktop
- `graphql_url`: GraphQL API endpoint
- `cache_ttl`: Cache duration for entity lookups
- `enable_semantic_search`: Similarity search

## Day-to-Day Usage

### Querying with GraphQL

**List all active specs**:

```graphql
query {
  specs(status: "active") {
    id
    title
    version
    dependencies {
      id
      title
    }
  }
}
```

**Find issues for a spec**:

```graphql
query {
  spec(id: "org.semmem.docs.specs.auth") {
    title
    implementedBy {
      number
      title
      state
      assignees
    }
  }
}
```

**Trace workflow** (spec → issue → PR):

```graphql
query {
  spec(id: "org.semmem.docs.specs.auth") {
    title
    implementedBy {
      number
      title
      fixedBy {
        number
        title
        state
        mergedAt
      }
    }
  }
}
```

**Search across entities**:

```graphql
query {
  search(query: "authentication", types: ["spec", "issue", "doc"]) {
    id
    type
    title
    score
  }
}
```

### Using MCP with Claude Desktop

**1. Configure Claude Desktop**

Edit `~/Library/Application Support/Claude/claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "semmem": {
      "command": "semmem",
      "args": ["--mcp", "--config", "/path/to/your/semmem.json"],
      "env": {}
    }
  }
}
```

**2. Restart Claude Desktop**

**3. Use MCP Tools**

Ask Claude:

```text
Show me all open tasks that are not blocked
```

Claude will use:

```javascript
semmem_list_tasks({
  status: "open",
  blocked: false
})
```

More examples:

```text
What specs depend on the auth spec?

Trace the workflow from spec auth to merged PRs

Find issues related to JWT authentication

Which specs have no implementation yet?
```

### Working with Spec-Kit

If you use [spec-kit](https://github.com/github/spec-kit):

**1. Create specs**:

```bash
# In your project
cd .specify
# Use spec-kit commands
/speckit.specify "Add JWT authentication"
```

**2. SemMem detects automatically**:

```shell
INFO FileWatcher detected change: .specify/specs/1-jwt-auth/spec.md
INFO SpecProcessor created entity: org.semmem.specs.1-jwt-auth
INFO GraphProcessor stored entity in graph
```

**3. Query via GraphQL**:
```graphql
query {
  spec(id: "org.semmem.specs.1-jwt-auth") {
    title
    status
    dependencies {
      title
    }
  }
}
```

**4. Task tracking** (Phase 5, coming soon):
- Generate tasks with `/speckit.tasks`
- SemMem auto-creates TaskEntity
- Query: `tasks(spec_id: "1-jwt-auth")`
- Optional GitHub issue sync

See [SPEC_KIT_INTEGRATION.md](./SPEC_KIT_INTEGRATION.md) for detailed workflow.

### GitHub Integration (Phase 2+)

**1. Configure GitHub sync**:
```json
{
  "type": "github_sync",
  "config": {
    "token_file": "~/.github/token",
    "owner": "your-org",
    "repo": "your-repo",
    "sync_issues": true,
    "sync_discussions": true,
    "sync_prs": true,
    "poll_interval": "5m"
  }
}
```

**2. SemMem syncs automatically**:
```
INFO GitHubSync fetched 42 issues
INFO IssueProcessor created 42 entities
INFO Detected relationships: 15 implements, 8 fixes, 3 references
```

**3. Query relationships**:
```graphql
query {
  issue(number: 42) {
    title
    implements {
      id
      title
    }
    fixedBy {
      number
      title
      state
    }
  }
}
```

## Common Workflows

### Spec-Driven Development

```
1. Write spec (spec-kit or manual)
   → SemMem detects and creates SpecEntity

2. Generate tasks (spec-kit)
   → SemMem creates TaskEntity (Phase 5)

3. Create GitHub issue
   → Reference spec: "Implements spec: auth.md"
   → SemMem links issue → spec

4. Create PR
   → Reference issue: "Fixes #42"
   → SemMem links PR → issue → spec

5. Query workflow
   → GraphQL: spec → tasks → issues → PRs
   → Complete traceability
```

### Finding Work

**Via GraphQL**:
```graphql
query {
  tasks(status: "open", blocked: false) {
    id
    title
    parent_spec {
      title
    }
  }
}
```

**Via MCP (Claude)**:
```
Show me unblocked tasks for the authentication spec
```

**Future (Phase 5)**:
```bash
semmem task list --status open --unblocked
```

### Impact Analysis

**What depends on this spec?**:
```graphql
query {
  spec(id: "org.semmem.specs.auth") {
    title
    dependents {
      id
      title
      status
    }
  }
}
```

**What breaks if I change this decision?**:
```graphql
query {
  decision(number: 7) {
    title
    supersedes {
      id
      title
    }
    affectedBy {
      ... on Spec {
        title
      }
      ... on Issue {
        number
        title
      }
    }
  }
}
```

## Troubleshooting

### SemMem Won't Start

**Check infrastructure**:
```bash
# NATS running?
docker ps | grep nats

# semembed running?
curl http://localhost:8080/health
```

**Check config**:
```bash
# Validate JSON
cat semmem.json | jq .

# Test with minimal config
semmem --config minimal-config.json
```

### GraphQL Returns Empty Results

**Check if entities exist**:
```bash
# Watch NATS for entity events
nats sub "semmem.entities.>"
```

**Trigger file change**:
```bash
# Touch a spec file
touch docs/specs/auth.md

# Check SemMem logs
# Should see: "FileWatcher detected change"
```

**Query directly**:
```graphql
query {
  specs {
    id
  }
}
```

### MCP Tools Not Available in Claude

**Check Claude Desktop config**:
```bash
cat ~/Library/Application\ Support/Claude/claude_desktop_config.json

# Verify path to semmem binary
which semmem
```

**Check SemMem MCP mode**:
```bash
semmem --mcp --config semmem.json

# Should start in stdio mode
# Logs go to stderr
```

**Restart Claude Desktop** after config changes.

### FileWatcher Not Detecting Changes

**Check watch paths**:
```json
{
  "watch_paths": [
    "/absolute/path/to/specs"  // Use absolute paths if relative doesn't work
  ]
}
```

**Check patterns**:
```bash
# Test glob pattern
ls docs/specs/*.md

# Should match files you expect
```

**Check ignore patterns**:
```json
{
  "ignore_patterns": [
    "README.md",
    "**/archive/**"
  ]
}
```

## Performance Tips

### GraphQL Query Optimization

**Use fragments** for reusable fields:
```graphql
fragment SpecFields on Spec {
  id
  title
  status
  version
}

query {
  spec(id: "auth") {
    ...SpecFields
    dependencies {
      ...SpecFields
    }
  }
}
```

**Limit depth** for large graphs:
```graphql
query {
  spec(id: "auth") {
    dependencies {
      # Don't query dependencies of dependencies
      # unless you need them
    }
  }
}
```

### FileWatcher Tuning

**Increase debounce** if making many rapid changes:
```json
{
  "debounce_ms": 1000  // Wait 1 second after last change
}
```

**Ignore large directories**:
```json
{
  "ignore_patterns": [
    "**/node_modules/**",
    "**/vendor/**",
    "**/.git/**"
  ]
}
```

## Best Practices

### Specification Files

**Use frontmatter** for metadata:
```markdown
---
title: JWT Authentication
status: active
version: 1.0.0
dependencies:
  - user-auth
---

# JWT Authentication

...
```

**Link to related specs**:
```markdown
This depends on [User Authentication](./user-auth.md).
```

**Reference GitHub issues**:
```markdown
Implements #42
See discussion #15
```

### GitHub Issues

**Reference specs explicitly**:
```
Implements spec: docs/specs/auth.md
```

**Link to related issues**:
```
Related to #41
Blocks #43
```

### Pull Requests

**Link to issues and specs**:
```
Implements spec: docs/specs/auth.md
Fixes #42
```

## Upgrading

### When New Versions Release

**1. Stop SemMem**:
```bash
# Gracefully stop
kill -TERM $(pgrep semmem)
```

**2. Upgrade binary**:
```bash
# If using Go
go install github.com/c360/semstreams/semmem/cmd/semmem@latest

# Or download new binary
```

**3. Check config compatibility**:
```bash
# Review CHANGELOG for config changes
cat CHANGELOG.md
```

**4. Restart**:
```bash
semmem --config semmem.json
```

## Getting Help

### Documentation

- **This guide**: Using SemMem in your project
- [STRATEGIC_VISION.md](./STRATEGIC_VISION.md): Why SemMem exists
- [SPEC_KIT_INTEGRATION.md](./SPEC_KIT_INTEGRATION.md): Spec-kit workflow
- [CONTRIBUTING.md](./CONTRIBUTING.md): Contributing code

### Support

- **GitHub Issues**: Bug reports, feature requests
- **GitHub Discussions**: Questions, usage help
- **Slack/Discord**: Quick questions (if available)

### FAQ

**Q: Do I need spec-kit to use SemMem?**
A: No. SemMem works with any markdown specs. Spec-kit is optional but recommended.

**Q: Can I use SemMem without GraphQL knowledge?**
A: Yes, via MCP with Claude. GraphQL Playground helps learn queries.

**Q: Does SemMem replace GitHub Issues?**
A: No. SemMem adds semantic layer on top. GitHub Issues remain visible.

**Q: Can I use SemMem for private repos?**
A: Yes. Configure GitHub token for private repo access.

**Q: What's the difference between SemMem and bd?**
A: See [STRATEGIC_VISION.md](./STRATEGIC_VISION.md#semmem-vs-bd)

## Next Steps

**New Users**:
1. Start with minimal config (specs only)
2. Explore GraphQL Playground
3. Add GitHub sync when comfortable
4. Integrate MCP with Claude

**Spec-Kit Users**:
1. Configure FileWatcher for `.specify/specs`
2. Use GraphQL to query specs
3. Wait for Phase 5 (task tracking)

**Teams**:
1. Setup shared infrastructure (NATS, semembed)
2. Configure GitHub sync for your org/repo
3. Train team on GraphQL basics
4. Integrate MCP for AI-assisted development

## Summary

**SemMem provides**:
- Semantic issue tracking with traceability
- GraphQL API for flexible queries
- MCP tools for AI agent access
- Transparent spec-kit integration

**Getting started**:
1. Install SemMem + infrastructure
2. Create configuration (specs + GraphQL)
3. Query via GraphQL Playground
4. Optional: Add MCP for Claude

**Day-to-day**:
- Write specs → SemMem auto-detects
- Query relationships via GraphQL or MCP
- Full traceability: spec → task → issue → PR → code

For more details on specific features, see the related documentation in `docs/`.

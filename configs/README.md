# SemMem Configuration Examples

SemMem is a self-referencing development memory system built on SemStreams
that creates a living knowledge graph of specifications, issues, code context,
decisions, and community conversations.

## Available Configurations

### semmem-dev.json
**Development configuration for local specs/docs watching**

**Components:**
- FileWatcher (specs/ directory) → `semmem.raw.specs`
- FileWatcher (docs/ directory) → `semmem.raw.docs`
- SpecProcessor → `semmem.entities.spec`
- DocsProcessor → `semmem.entities.doc`
- GraphProcessor (semantic graph storage)
- GraphQL Server (port 8080) for queries
- MCP Server (stdio transport) for AI integration

**Services:**
- Component Manager (orchestration)
- Metrics (Prometheus at :9091/metrics)
- Message Logger (debugging)

**Use Case:** Local development with file system watching, no GitHub integration.

**Environment Variables:**
- `SEMMEM_CONFIG` - Config file path (default: configs/semmem-dev.json)
- `SEMMEM_LOG_LEVEL` - Log level: debug, info, warn, error (default: info)
- `SEMMEM_NATS_URLS` - NATS server URL (default: nats://localhost:4222)

**Running:**
```bash
# From workspace root
./bin/semmem --config semmem/configs/semmem-dev.json

# Or with environment variables
export SEMMEM_CONFIG=semmem/configs/semmem-dev.json
export SEMMEM_LOG_LEVEL=debug
./bin/semmem

# Access endpoints
# GraphQL: http://localhost:8080/graphql
# Metrics: http://localhost:9091/metrics
```

### semmem-github.json
**GitHub integration configuration**

**Additional Components** (vs semmem-dev.json):
- GitHubIssueSync → `semmem.raw.github.issues`
- GitHubDiscussionSync → `semmem.raw.github.discussions`
- GitHubPRSync → `semmem.raw.github.prs`
- IssueProcessor → `semmem.entities.issue`
- DiscussionProcessor → `semmem.entities.discussion`
- PRProcessor → `semmem.entities.pr`

**Use Case:** Full GitHub integration with Issues, Discussions, and Pull Requests.

**Environment Variables** (in addition to semmem-dev.json):
- `GITHUB_TOKEN` - **Required** GitHub personal access token with repo read access

**Running:**
```bash
# Export GitHub token
export GITHUB_TOKEN=ghp_your_token_here

# Run semmem
./bin/semmem --config semmem/configs/semmem-github.json
```

**GitHub Permissions Required:**
- `repo` - Full control of private repositories (or `public_repo` for public only)
- `read:discussion` - Read discussions
- `read:org` - Read organization data (if using org repos)

### semmem-minimal.json
**Minimal testing configuration**

**Components:**
- FileWatcher (specs/ only) → `semmem.raw.specs`
- SpecProcessor → `semmem.entities.spec`
- Message Logger (DEBUG level)

**Services:**
- Component Manager
- Message Logger only (no metrics)

**Use Case:** Testing, development, CI/CD pipelines. Minimal component set for
fast startup and focused testing.

**Running:**
```bash
./bin/semmem --config semmem/configs/semmem-minimal.json
```

## Configuration Structure

All SemMem configurations follow the SemStreams configuration schema:

```json
{
  "version": "1.0.0",
  "platform": {
    "org": "semstreams",
    "id": "semmem-dev",
    "type": "semantic-memory",
    "instance_id": "semmem-dev-001",
    "environment": "development"
  },
  "nats": {
    "urls": ["nats://localhost:4222"]
  },
  "services": {
    "component-manager": { ... },
    "metrics": { ... },
    "message-logger": { ... }
  },
  "components": {
    "component_name": {
      "type": "input|processor|output|storage",
      "name": "component_type",
      "enabled": true,
      "config": { ... }
    }
  }
}
```

## Component Status

Components marked with `"enabled": false` are placeholders for future implementation.
As each component is developed, set `"enabled": true` to activate it.

**Current Status:**
- ✅ GraphProcessor (SemStreams core)
- ⏳ FileWatcher input component
- ⏳ GitHub sync input components
- ⏳ Spec/Docs/Issue/Discussion/PR processors
- ⏳ GraphQL server output
- ⏳ MCP server output

## Subject Hierarchy

SemMem uses the following NATS subject hierarchy:

```
semmem.raw.*              - Raw input data
  .raw.specs              - Specification files
  .raw.docs               - Documentation files
  .raw.github.issues      - GitHub Issues
  .raw.github.discussions - GitHub Discussions
  .raw.github.prs         - GitHub Pull Requests

semmem.entities.*         - Parsed entities
  .entities.spec          - Spec entities
  .entities.doc           - Doc entities
  .entities.issue         - Issue entities
  .entities.discussion    - Discussion entities
  .entities.pr            - PR entities

semmem.graph.events       - Graph mutation events
```

## Customization

To create a custom configuration:

1. Copy one of the example configs
2. Update `platform.id` and `platform.instance_id` to unique values
3. Adjust component `enabled` flags as needed
4. Configure component-specific settings
5. Set appropriate `watch_path`, `owner`, `repo` values

## Validation

Validate your configuration before running:

```bash
./bin/semmem --config path/to/config.json --validate
```

This will parse the config and report any errors without starting services.

## Troubleshooting

**NATS Connection Failed:**
- Ensure NATS server is running: `docker run -p 4222:4222 nats:latest`
- Check `SEMMEM_NATS_URLS` environment variable
- Verify firewall allows connection to port 4222

**Component Not Starting:**
- Check component `"enabled": true` in config
- Review logs for registration errors
- Verify component is implemented (see Component Status above)

**GitHub Sync Issues:**
- Verify `GITHUB_TOKEN` is set and valid
- Check token has required permissions
- Review rate limiting (5000 requests/hour for authenticated requests)

## Development

When developing new SemMem components:

1. Create component package (e.g., `input/filewatcher/`)
2. Implement `Register(registry)` function
3. Add registration call to `componentregistry/register.go`
4. Update config `"enabled": true` to activate
5. Test with minimal config first

See `componentregistry/doc.go` for component registration pattern details.

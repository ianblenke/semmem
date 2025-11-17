# Spec-Kit Integration Guide

**Status**: Supported
**Spec-Kit Version**: Compatible with all versions
**Last Updated**: 2025-11-12

## Overview

SemMem is fully compatible with [GitHub Spec-Kit](https://github.com/github/spec-kit), the toolkit for spec-driven development with AI. You can use spec-kit to generate specifications and SemMem will automatically:

- Parse spec-kit specification files
- Track specs in the semantic graph
- Link specs to GitHub issues, PRs, and discussions
- Provide semantic queries over your spec-driven workflow

**Key Value Proposition**: Spec-kit creates amazing specs, SemMem provides the semantic layer for tracking, governance, and automated workflows.

## What is Spec-Kit?

Spec-kit is GitHub's toolkit for **spec-driven development** - a methodology where you write detailed specifications before implementing features. It provides:

- `/speckit.constitution` - Create project principles
- `/speckit.specify` - Define feature requirements
- `/speckit.plan` - Create technical plans
- `/speckit.tasks` - Generate task lists
- `/speckit.implement` - Execute implementation

Spec-kit stores artifacts in `.specify/` directory structure and uses AI agents (Claude, Copilot, etc.) to generate specifications.

## Compatibility

### What SemMem Supports

✅ **Spec-kit specification files** - Any markdown in `.specify/specs/`
✅ **YAML frontmatter** - Flexible parsing, no required fields
✅ **Cross-references** - Detects `[text](path.md)` links between specs
✅ **Issue references** - Detects `#123` and `GH-123` patterns
✅ **Discussion references** - Detects `/discussions/10` patterns
✅ **Any directory structure** - Configure watch paths

### SemMem's Flexible Parser

SemMem uses a **generic markdown parser** that works with spec-kit and any other reasonable spec format:

```go
// Supported frontmatter fields (all optional)
---
title: Feature Name              // Spec title
status: active | draft | deprecated
version: 1.0.0                   // Semantic version
author: Team Name
category: backend | frontend | infrastructure
dependencies:                    // Other specs this depends on
  - auth
  - storage
custom_field: any value          // Unknown fields are ignored
---
```

**Fallback Behavior**:
- No `title`? Extracted from first H1 heading
- No frontmatter at all? Uses H1 + detects references via regex
- Custom fields? Ignored, won't cause errors

**This means spec-kit files work out of the box** - no special handling needed.

## Setup Guide

### Step 1: Initialize Spec-Kit (Optional)

If you're starting fresh:

```bash
# Initialize spec-kit in your project
# (Follow spec-kit documentation)
mkdir -p .specify/specs
mkdir -p .specify/memory
```

### Step 2: Configure SemMem

Configure FileWatcher to monitor spec-kit directories:

```json
{
  "components": [
    {
      "type": "filewatcher",
      "config": {
        "watch_paths": [
          ".specify/specs",
          "docs/specs"
        ],
        "patterns": ["*.md"],
        "ignore_patterns": ["README.md", "**/archive/**"],
        "output_subject": "semmem.file_events.specs"
      }
    },
    {
      "type": "spec_processor",
      "config": {
        "input_subject": "semmem.file_events.specs",
        "output_subject": "semmem.entities.specs",
        "spec_prefix": "org.semmem.docs.specs"
      }
    }
  ]
}
```

### Step 3: Start SemMem

```bash
cd semstreams
task integration:start  # Starts NATS + semembed
cd semmem
go run main.go          # Starts SemMem with your config
```

SemMem will automatically:
1. Detect existing spec files in `.specify/specs/`
2. Parse specifications and extract metadata
3. Create entities in the semantic graph
4. Detect cross-references and create edges
5. Watch for changes and update graph in real-time

### Step 4: Query Your Specs

Use GraphQL to query the semantic graph:

```graphql
query GetSpec {
  spec(id: "org.semmem.docs.specs.auth") {
    title
    status
    version
    dependencies {
      id
      title
      status
    }
    implementedBy {
      number
      title
      state
    }
  }
}
```

Or use MCP tools from Claude Desktop:

```typescript
// In Claude Desktop
semmem_get_spec({
  name: "auth",
  include_dependencies: true,
  include_implementations: true
})
```

## Workflow Integration

### Spec-Driven Development Flow

```
┌──────────────────────────────────────────────────────────────┐
│ 1. Spec Creation (Spec-Kit)                                  │
│    /speckit.specify "Add JWT authentication"                 │
│    → Creates .specify/specs/1-jwt-auth/spec.md              │
└───────────────────────┬──────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ 2. SemMem Detection (Automatic)                              │
│    FileWatcher → SpecProcessor → GraphProcessor              │
│    → Spec entity created in semantic graph                   │
└───────────────────────┬──────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ 3. Task Generation (Spec-Kit)                                │
│    /speckit.tasks                                            │
│    → Creates .specify/specs/1-jwt-auth/checklists/tasks.md  │
└───────────────────────┬──────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ 4. Issue Creation (Future: semstreams-ajz)                   │
│    SemMem auto-creates GitHub issues from tasks              │
│    → Issue #42: "Implement JWT token generation"            │
│    → Issue #43: "Add token refresh endpoint"                │
└───────────────────────┬──────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ 5. GitHub Sync (Phase 2: Existing)                          │
│    GitHubSync → IssueProcessor → GraphProcessor              │
│    → Issues linked to spec in semantic graph                 │
└───────────────────────┬──────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ 6. Implementation & PRs (Developer)                          │
│    Create PR #123: "Implement JWT authentication"           │
│    PR description: "Implements spec 1-jwt-auth, fixes #42"  │
└───────────────────────┬──────────────────────────────────────┘
                        │
                        ▼
┌──────────────────────────────────────────────────────────────┐
│ 7. Full Workflow Query (SemMem)                             │
│    Query: "Show me all specs with incomplete tasks"         │
│    Query: "Trace spec → issues → PRs for auth feature"      │
└──────────────────────────────────────────────────────────────┘
```

### Example Queries

**Find specs with no implementations:**
```graphql
query UnimplementedSpecs {
  specs(status: "active") {
    title
    status
    implementedBy {
      number
    }
  }
  # Filter client-side for empty implementedBy arrays
}
```

**Trace spec to merged PRs:**
```graphql
query SpecToCode {
  spec(id: "org.semmem.docs.specs.jwt-auth") {
    title
    implementedBy {
      number
      state
      fixedBy {
        number
        state
        mergedAt
      }
    }
  }
}
```

**Find specs blocking other specs:**
```graphql
query SpecDependencies {
  spec(id: "org.semmem.docs.specs.advanced-auth") {
    title
    dependencies {
      id
      title
      status
    }
  }
}
```

## Spec-Kit Task Automation (Future)

**Issue**: [semstreams-ajz](../../../.beads/beads.base.jsonl)

Spec-kit generates task checklists in `.specify/specs/{number}-{name}/checklists/*.md`:

```markdown
## Implementation Tasks

- [ ] Create JWT token generation endpoint
- [ ] Implement token validation middleware
- [ ] Add token refresh logic
- [ ] Write integration tests
```

**Proposed Automation** (Phase 5):

SemMem will:
1. Detect task markdown files in spec directories
2. Parse checkbox tasks
3. Auto-create GitHub issues with proper labels
4. Link issues back to originating spec
5. Update task checkboxes when issues are closed

**Value**:
- Eliminates manual task-to-issue creation
- Maintains traceability (spec → task → issue → PR)
- Enables governance queries ("which spec tasks are incomplete?")
- Solves spec-kit's task tracking weakness

## Advanced: Custom Spec Formats

SemMem's generic parser works with any reasonable spec format:

### Format 1: Spec-Kit (Supported)
```markdown
# Feature: JWT Authentication

## Overview
Implement JWT-based authentication...

## Requirements
- REQ-001: Token generation
- REQ-002: Token validation

## Success Criteria
- Tokens expire after 1 hour
- Refresh tokens work correctly
```

### Format 2: YAML-Heavy (Supported)
```markdown
---
title: JWT Authentication
status: active
version: 1.0.0
author: Backend Team
category: security
requirements:
  - id: REQ-001
    description: Token generation
  - id: REQ-002
    description: Token validation
---

# Implementation Notes
...
```

### Format 3: RFC-Style (Supported)
```markdown
# RFC 001: JWT Authentication

**Status**: Proposed
**Author**: Alice
**Date**: 2025-11-10

## Abstract
This RFC proposes...

## Specification
The system SHALL...
```

**All three formats work** because SemMem:
- Parses any YAML frontmatter
- Extracts title from H1 if no frontmatter
- Detects references via generic regex patterns
- Ignores unknown fields gracefully

## Configuration Reference

### Minimal Config (Spec-Kit Defaults)

```json
{
  "components": [
    {
      "type": "filewatcher",
      "config": {
        "watch_paths": [".specify/specs"],
        "output_subject": "semmem.file_events.specs"
      }
    },
    {
      "type": "spec_processor",
      "config": {
        "input_subject": "semmem.file_events.specs"
      }
    }
  ]
}
```

### Full Config (Multiple Spec Directories)

```json
{
  "components": [
    {
      "type": "filewatcher",
      "config": {
        "watch_paths": [
          ".specify/specs",
          "docs/specs",
          "docs/rfcs"
        ],
        "patterns": ["*.md"],
        "ignore_patterns": [
          "README.md",
          "**/archive/**",
          "**/templates/**"
        ],
        "recursive": true,
        "debounce_ms": 500,
        "output_subject": "semmem.file_events.specs"
      }
    },
    {
      "type": "spec_processor",
      "config": {
        "input_subject": "semmem.file_events.specs",
        "output_subject": "semmem.entities.specs",
        "spec_prefix": "org.semmem.docs.specs",
        "detect_cross_refs": true,
        "detect_issue_refs": true,
        "detect_discussion_refs": true
      }
    }
  ]
}
```

## FAQ

### Q: Do I need to use spec-kit?

**A**: No. SemMem works with any markdown specification format. Spec-kit is optional but recommended for its AI-powered spec generation.

### Q: Can I use both .specify/specs and docs/specs?

**A**: Yes. Configure FileWatcher to watch multiple directories:
```json
"watch_paths": [".specify/specs", "docs/specs"]
```

### Q: What if my specs don't have YAML frontmatter?

**A**: SemMem will extract the title from the first H1 heading and detect relationships via regex. Frontmatter is optional.

### Q: Do I need to modify existing specs?

**A**: No. SemMem's parser is designed to work with specs as-is. No modifications required.

### Q: Can SemMem handle spec-kit's task checklists?

**A**: Not yet. Task-to-issue automation is tracked in issue [semstreams-ajz](../../../.beads/beads.base.jsonl) and planned for Phase 5.

### Q: How do I link specs to GitHub issues?

**A**: Two ways:
1. **In specs**: Reference issues with `#42` or `Implements #42`
2. **In issues**: Reference specs with `Implements spec: auth` or links to spec files

SemMem detects both directions and creates bidirectional edges.

### Q: Can I use spec-kit with private repositories?

**A**: Yes. Both spec-kit and SemMem work with private repos. Configure GitHub authentication as needed.

### Q: What's the difference between SemMem and spec-kit?

**A**: Complementary tools:
- **Spec-kit**: AI-powered spec generation and templates
- **SemMem**: Semantic graph for tracking, governance, and automation

Use both together for maximum value.

## Examples

### Example 1: Simple Spec-Kit Spec

`.specify/specs/1-jwt-auth/spec.md`:
```markdown
# JWT Authentication

## Overview
Implement JWT-based authentication for API endpoints.

## Requirements
- Token generation on login
- Token validation middleware
- Token refresh endpoint

## Dependencies
This depends on the [User Authentication](../0-user-auth/spec.md) spec.

## Related Issues
Implements #42
```

**SemMem Output**:
```json
{
  "node": {
    "id": "org.semmem.docs.specs.1-jwt-auth",
    "type": "org.semmem.spec",
    "properties": {
      "title": "JWT Authentication",
      "file_path": ".specify/specs/1-jwt-auth/spec.md"
    }
  },
  "edges": [
    {
      "to_entity_id": "org.semmem.docs.specs.0-user-auth",
      "edge_type": "dependsOn"
    },
    {
      "to_entity_id": "org.semmem.github.issues.42",
      "edge_type": "implements"
    }
  ]
}
```

### Example 2: YAML Frontmatter Spec

`.specify/specs/2-rate-limiting/spec.md`:
```markdown
---
title: API Rate Limiting
status: active
version: 1.0.0
category: infrastructure
dependencies:
  - jwt-auth
---

# API Rate Limiting

Implement rate limiting for API endpoints...
```

**SemMem Output**:
```json
{
  "node": {
    "id": "org.semmem.docs.specs.2-rate-limiting",
    "type": "org.semmem.spec",
    "properties": {
      "title": "API Rate Limiting",
      "status": "active",
      "version": "1.0.0",
      "category": "infrastructure"
    }
  },
  "edges": [
    {
      "to_entity_id": "org.semmem.docs.specs.jwt-auth",
      "edge_type": "dependsOn"
    }
  ]
}
```

## Support

### Resources

- [Spec-Kit Documentation](https://github.com/github/spec-kit)
- [SemMem Strategic Vision](./STRATEGIC_VISION.md) - Why SemMem exists
- [SemMem User Guide](./USER_GUIDE.md) - Installation and configuration
- [SemMem Design Decisions](./DESIGN_DECISIONS.md) - Architecture rationale

### Issue Tracking

- **Spec-kit task automation**: [semstreams-ajz](../../../.beads/beads.base.jsonl)
- **SemMem issues**: `bd list` in project root

## Conclusion

SemMem and spec-kit are complementary tools:

- **Spec-kit**: Creates amazing specs with AI assistance
- **SemMem**: Provides semantic layer for tracking and governance

Together they enable:
- ✅ Automated spec-to-graph synchronization
- ✅ Semantic queries over spec relationships
- ✅ Traceability from spec → issue → PR → code
- 🚧 Future: Automated task-to-issue creation ([semstreams-ajz](../../../.beads/beads.base.jsonl))

**Get Started**: Configure FileWatcher to watch `.specify/specs/` and let SemMem do the rest!

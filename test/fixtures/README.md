# Test Fixtures

This directory contains sample data files used in SemMem tests.

## Structure

- `specs/` - Sample specification markdown files
- `docs/` - Sample documentation files
- `github/` - Sample GitHub API responses (Issues, Discussions, PRs)
- `entities/` - Sample entity JSON payloads

## Usage

Tests can load fixtures using standard Go file I/O:

```go
data, err := os.ReadFile("test/fixtures/specs/example-spec.md")
require.NoError(t, err)
```

Or use the fixtures package helpers (when implemented):

```go
spec := fixtures.LoadSpec(t, "example-spec.md")
```

## Adding Fixtures

When adding new test fixtures:

1. Keep them realistic but minimal
2. Include edge cases (empty files, malformed data, etc.)
3. Document what each fixture tests
4. Use descriptive filenames

## Maintenance

Fixtures should be updated when:
- Entity schema changes
- New processors are added
- New edge cases are discovered

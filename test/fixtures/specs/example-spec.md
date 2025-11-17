# Example Specification

**Status**: Draft
**Author**: Test Author
**Date**: 2024-01-15

## Overview

This is an example specification document for testing the SpecProcessor component.

## Requirements

### REQ-001: File Watching
The system SHALL monitor specification directories for changes.

### REQ-002: Entity Extraction
The system SHALL extract entities and relationships from specification files.

## Architecture

The system uses a three-tier architecture:
1. Input components (FileWatcher)
2. Processor components (SpecProcessor)
3. Storage components (GraphProcessor)

## References

- Related to: [Another Spec](another-spec.md)
- Implements: [Core Requirements](../requirements.md)

## Decisions

### DEC-001: Use Markdown Format
We decided to use Markdown for all specifications because it's human-readable and tool-friendly.

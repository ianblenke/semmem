# Architecture Overview

This document provides a high-level overview of the SemStreams architecture.

## Core Concepts

SemStreams is an event-driven semantic stream processing framework. It provides:

- **Component System**: Modular input/processor/output/storage components
- **Event-Driven**: NATS-based messaging for decoupled communication
- **Semantic Graph**: Knowledge graph for relationships and context
- **Zero-Domain**: Framework is domain-agnostic

## Key Specifications

The architecture is driven by several key specifications:

- [Authentication](../../specs/auth.md) - Security and access control
- [Storage](../../specs/storage.md) - Data persistence and retrieval

## Components

### Input Components
- FileWatcher: Monitor filesystem changes
- WebSocket: Real-time data ingestion
- UDP: Low-latency telemetry

### Processor Components
- GraphProcessor: Build semantic knowledge graph
- SpecProcessor: Parse specification files
- Custom processors for domain logic

### Storage Components
- ObjectStore: Content-addressable blob storage
- GraphStore: Triple store for relationships
- IndexEngine: Search and semantic queries

### Output Components
- GraphQL: Token-efficient API for AI agents
- WebSocket: Real-time data streaming
- MCP: Model Context Protocol for LLM integration

## References

See the [Storage Specification](../../specs/storage.md) for detailed storage architecture.

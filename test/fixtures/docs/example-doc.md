# Example Documentation

## Getting Started

This document explains how to get started with SemMem.

## Installation

```bash
go get github.com/c360/semmem
```

## Configuration

Create a configuration file:

```json
{
  "platform": {
    "org": "example",
    "id": "semmem-dev"
  }
}
```

## Usage

Start the application:

```bash
./bin/semmem --config configs/semmem-dev.json
```

## API Reference

### Query Endpoint

`POST /graphql`

Accepts GraphQL queries for semantic search.

## See Also

- [Specification](../specs/example-spec.md)
- [GitHub Issues](https://github.com/org/repo/issues)

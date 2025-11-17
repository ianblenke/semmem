# API Rate Limiting

**Status**: Draft
**Priority**: P2
**Owner**: Infrastructure Team

## Overview

Implement rate limiting for API endpoints to prevent abuse and ensure fair resource allocation.

## Requirements

### REQ-001: Rate Limit Enforcement
- Limit: 100 requests per minute per API key
- Limit: 1000 requests per hour per API key
- Return 429 status when limit exceeded

### REQ-002: Rate Limit Headers
Include headers in all responses:
- `X-RateLimit-Limit`: Maximum requests
- `X-RateLimit-Remaining`: Remaining requests
- `X-RateLimit-Reset`: Unix timestamp when limit resets

## Dependencies

Depends on:
- JWT Authentication (spec 001-jwt-auth)
- Redis infrastructure

## References

Issue: #125

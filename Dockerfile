# Multi-stage Dockerfile for SemMem
# Stage 1: Build the Go binary
FROM golang:alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates

WORKDIR /build

# Copy semstreams to parent directory (required by replace directive ../semstreams)
COPY semstreams /semstreams

# Copy semmem source
COPY semmem /build

# Download dependencies (../semstreams resolves to /semstreams from /build)
RUN go mod download

# Build the semmem binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o semmem ./cmd/semmem

# Stage 2: Create minimal runtime image
FROM alpine:latest

# Install runtime dependencies
RUN apk add --no-cache ca-certificates

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/semmem /app/semmem

# Create data directory
RUN mkdir -p /data

# Expose ports
# 8080: HTTP API
# 8081: GraphQL endpoint
EXPOSE 8080 8081

# Health check
HEALTHCHECK --interval=15s --timeout=5s --retries=3 --start-period=30s \
  CMD wget --spider -q http://localhost:8080/health || exit 1

# Run semmem
ENTRYPOINT ["/app/semmem"]

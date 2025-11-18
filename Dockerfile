# Multi-stage Dockerfile for SemMem
# Stage 1: Build the Go binary
FROM golang:1.21-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates

WORKDIR /build

# Copy go mod files and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the semmem binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o semmem ./cmd/semmem

# Stage 2: Create minimal runtime image
FROM alpine:latest

# Install runtime dependencies
RUN apk add --no-cache ca-certificates

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/semmem /app/semmem

# Copy configuration files if they exist
COPY --from=builder /build/configs /app/configs 2>/dev/null || true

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

# Multi-stage Dockerfile for tradestation-go
# Using Go 1.23 (latest stable as of December 2025)

# Build stage
FROM golang:1.23-alpine AS builder

# Install build dependencies
RUN apk add --no-cache \
    git \
    ca-certificates \
    tzdata \
    make

# Set working directory
WORKDIR /build

# Copy go mod files first for better caching
COPY library/go.mod library/go.sum ./
RUN go get github.com/sirupsen/logrus@latest && \
    go mod download && \
    go mod tidy

# Copy go.mod and go.sum (module root)
COPY library/go.mod library/go.sum ./

# Copy library source code, excluding main.go, cmd/, and pkginfo/ to avoid package conflict
# Only copy .go files from library root (package tradestation)
COPY library/ ./library-temp/
RUN find library-temp -maxdepth 1 -name "*.go" ! -name "main.go" -exec cp {} . \; && \
    cp -r library-temp/pkginfo ./pkginfo/ 2>/dev/null || true && \
    rm -rf library-temp

# Copy server source code to separate directory (package main)
COPY server/ ./server/

# Update go.sum with all dependencies
RUN go get github.com/sirupsen/logrus@latest && \
    go mod tidy && \
    go mod verify

# Build the server application from server package
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags='-w -s -extldflags "-static"' \
    -a -installsuffix cgo \
    -o /tradestation-go \
    -buildvcs=false \
    ./server

# Final stage - use alpine for minimal size with shell support
FROM alpine:latest

# Install CA certificates, timezone data, and wget for healthcheck
RUN apk --no-cache add ca-certificates tzdata wget && \
    addgroup -g 65532 -S nonroot && \
    adduser -u 65532 -S nonroot -G nonroot

# Copy timezone data
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

# Copy CA certificates
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy the binary
COPY --from=builder /tradestation-go /tradestation-go

# Create directory for TradeStation state with write permissions
RUN mkdir -p /app/.tradestation && chmod 777 /app/.tradestation

WORKDIR /app

# Expose port
EXPOSE 3000

# Health check - use wget to check HTTP endpoint
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:3000/health || exit 1

# Run the application
ENTRYPOINT ["/tradestation-go"]

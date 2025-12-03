# ============================================================================
# Build Stage: Compile the Go application
# ============================================================================
FROM golang:1.23-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates

# Set the working directory
WORKDIR /build

# Copy go.mod and go.sum
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the entire project
COPY . .

# Build the binary with optimizations
# - ldflags reduces binary size and removes debug info
# - CGO_ENABLED=0 for static binary (distroless compatibility)
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build \
    -ldflags="-w -s" \
    -o relayer-farm \
    ./app/main.go

# ============================================================================
# Final Stage: Minimal runtime image
# ============================================================================
FROM gcr.io/distroless/static-debian11

# Metadata labels
LABEL description="Blockchain Relayer Farm - Transaction relay service"
LABEL version="1.0"

# Set the working directory in the final image
WORKDIR /app

# Copy the compiled binary from the builder stage
COPY --from=builder /build/relayer-farm /app/relayer-farm

# Copy CA certificates from builder for HTTPS support
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Expose the API port
EXPOSE 8080

# Health check (optional - distroless can't run custom scripts, but we can expose a health endpoint)
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD ["/app/relayer-farm"]

# Set user to nobody for security (distroless default is already restricted)
USER nobody:nobody

# Command to run the application
# Note: Configuration is provided via environment variables or mounted volumes at runtime
# Example: docker run -e CONFIG_PATH=/config/config.yaml -v /path/to/config:/config relayer-farm
ENTRYPOINT ["/app/relayer-farm"]
CMD []
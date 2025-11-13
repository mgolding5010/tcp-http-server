# Build stage
FROM --platform=$BUILDPLATFORM golang:1.21-alpine AS builder

# Add build arguments for multi-platform support
ARG TARGETOS
ARG TARGETARCH
ARG BUILDPLATFORM

# Install protoc and protoc-gen-go
RUN apk add --no-cache protoc

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Install protoc plugins (compatible versions)
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.31.0
RUN go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.2.0

# Copy source code
COPY . .

# Generate protobuf code directly
RUN export PATH=$PATH:$(go env GOPATH)/bin && \
    protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    proto/echo.proto

# Build the application with proper cross-compilation
RUN GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -o echo-server main.go grpc_server.go http_server.go

# Runtime stage
FROM --platform=$TARGETPLATFORM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

# Create non-root user
RUN adduser -D -s /bin/sh appuser

# Set working directory
WORKDIR /app

# Copy binary from builder stage
COPY --from=builder /app/echo-server .

# Change ownership to non-root user
RUN chown appuser:appuser echo-server

# Switch to non-root user
USER appuser

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# Run the server
CMD ["./echo-server", "-port=8080"]

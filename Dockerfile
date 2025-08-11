# syntax=docker/dockerfile:1

# ----------------------
# 1. Build stage
# ----------------------
FROM golang:1.23-alpine AS builder

# Enable Go modules and set working directory
WORKDIR /app

# Install build tools
RUN apk add --no-cache git

# Copy go mod and sum first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the code
COPY . .

# Build the Go binary
# - Trim path, disable CGO for portability
RUN CGO_ENABLED=0 GOOS=linux GOARCH=$(go env GOARCH) go build -o server main.go

# ----------------------
# 2. Final stage
# ----------------------
FROM alpine:latest

# Set working directory
WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/server .

# Expose port
EXPOSE 9091

# Run the binary
CMD ["./server"]

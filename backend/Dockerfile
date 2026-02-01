# Build stage
FROM golang:1.25.5-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git

# Copy go mod files first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -o /server ./cmd/server

# Runtime stage
FROM alpine:3.21

WORKDIR /app

# Install CA certificates and debugging tools
RUN apk add --no-cache \
    ca-certificates \
    tzdata \
    curl \
    bind-tools \
    busybox-extras \
    netcat-openbsd \
    jq

# Copy binary from builder
COPY --from=builder /server /app/server

# Copy config files and migrations
COPY config/ /app/config/
COPY db/migrations/ /app/db/migrations/

EXPOSE 8080

ENTRYPOINT ["/app/server"]

FROM golang:1.21-alpine AS builder

WORKDIR /build

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application (no CGO needed with pure Go SQLite driver)
RUN go build -o backend .

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates wget git

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/backend .

# Copy database file (will be created if doesn't exist)
VOLUME ["/app/data"]

# Expose port
EXPOSE 8080

# Set default environment variables
ENV PORT=8080
ENV DB_PATH=/app/data/test_results.db

# Run the backend server
CMD ["./backend"]


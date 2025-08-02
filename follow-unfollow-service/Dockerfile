# Build Stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy go mod and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .



# Build the binary
RUN go build -o follow-unfollow-service

# Runtime Stage
FROM gcr.io/distroless/base-debian11

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/follow-unfollow-service .

# Expose port (ganti dengan port yang digunakan core-service)
EXPOSE 8081

# Command to run
CMD ["./follow-unfollow-service"]

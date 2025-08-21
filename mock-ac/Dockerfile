# Build stage
FROM golang:1.18-alpine AS builder

WORKDIR /app

# Copy the source code first
COPY . .

# Download dependencies and create/update go.sum
RUN go mod tidy

# Build the Go application
# CGO_ENABLED=0 is important for creating a static binary that can run in a minimal container.
# -o /app/mock-ac creates the binary named mock-ac in the /app directory.
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/mock-ac .

# Runtime stage
FROM alpine:latest

# The mock admission controller needs a /cert directory.
RUN mkdir /cert

WORKDIR /root/

# Copy the compiled binary from the builder stage
COPY --from=builder /app/mock-ac .

# Expose the port the application listens on
EXPOSE 8080

# Command to run the application
CMD ["./mock-ac"]

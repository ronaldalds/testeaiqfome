# Stage 1: Build the binary
FROM golang:1.24-bookworm AS builder

# Set the working directory inside the container
WORKDIR /app

# Copy project source code
COPY . .

# Download dependencies
RUN go mod tidy

# Generate swagger docs to micro service
RUN go tool swag init -g ./cmd/api/main.go

# Build the binary
RUN go build -o main ./cmd/api

# Stage 2: Create the final image
FROM debian:bookworm-slim

# Install required dependencies
RUN apt-get update && apt-get install -y ca-certificates

# Copy the generated binary from the build stage
COPY --from=builder /app/main /

# Command to start the service
CMD ["/main"]

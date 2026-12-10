FROM golang:alpine AS builder

WORKDIR /app

# Copy go.mod and go.sum first to leverage Docker cache
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the application code
COPY . .

# Build the agent binary
# CGO_ENABLED=0 ensures a statically linked binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o agent-bin ./cmd/agent

# Use a minimal alpine image for the final stage
FROM alpine:latest

WORKDIR /app

# Install CA certificates (required for making HTTPS calls to SendGrid, Twilio, and Azure)
RUN apk --no-cache add ca-certificates

# Copy the compiled binary from the builder stage
COPY --from=builder /app/agent-bin .

# Expose the gRPC port
EXPOSE 50051

# Command to run the agent
CMD ["./agent-bin"]

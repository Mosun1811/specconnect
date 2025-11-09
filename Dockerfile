# Use Go base image
FROM golang:1.21

# Set working directory
WORKDIR /app

# Copy go mod files first for caching
COPY go.mod ./
RUN go mod download

# Copy all files
COPY . .

# Build binary
RUN go build -o specconnect ./cmd/main.go

# Expose the service port
EXPOSE 8080

# Start the server
CMD ["./specconnect"]

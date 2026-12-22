# Use official Go 1.24 image as base
FROM golang:1.24-bookworm

# Set environment variables
ENV CGO_ENABLED=0
ENV GOOS=linux
ENV GOARCH=amd64

# Install system dependencies
RUN apt-get update && apt-get install -y \
    curl \
    wget \
    git \
    build-essential \
    ca-certificates \
    gnupg \
    lsb-release \
    python3 \
    python3-pip \
    python3-venv \
    netcat-openbsd \
    && rm -rf /var/lib/apt/lists/*


# Install Redis (pinned to 8.12 for CI stability)
RUN curl -fsSL https://packages.redis.io/keys/deb | gpg --dearmor --yes -o /usr/share/keyrings/redis-archive-keyring.gpg \
    && chmod 644 /usr/share/keyrings/redis-archive-keyring.gpg \
    && echo "deb [signed-by=/usr/share/keyrings/redis-archive-keyring.gpg] https://packages.redis.io/deb $(lsb_release -cs) main" | tee /etc/apt/sources.list.d/redis.list \
    && echo 'Package: redis*' > /etc/apt/preferences.d/redis-8.12.pref \
    && echo 'Pin: version 6:8.12*' >> /etc/apt/preferences.d/redis-8.12.pref \
    && echo 'Pin-Priority: 1000' >> /etc/apt/preferences.d/redis-8.12.pref \
    && apt-get update \
    && apt-get install -y redis \
    && rm -rf /var/lib/apt/lists/*

# Create workspace directory
WORKDIR /workspace

# Copy go mod files first for better caching
COPY go.mod go.sum ./

# Download Go dependencies
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the project
RUN go build -o dist/main.out ./cmd/tester

# Expose port for Redis (if needed)
EXPOSE 6379

# Keep the container alive
CMD ["/bin/bash"]

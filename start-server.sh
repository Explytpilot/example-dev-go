#!/bin/bash

# Shiori Server Startup Script
# This script builds and starts Shiori server on a clean system

set -e

echo "🚀 Starting Shiori Server Setup..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.25+ first."
    echo "   Visit: https://golang.org/dl/"
    exit 1
fi

# Check Go version
GO_VERSION=$(go version | grep -o 'go[0-9]\+\.[0-9]\+' | sed 's/go//')
REQUIRED_VERSION="1.25"

if [ "$(printf '%s\n' "$REQUIRED_VERSION" "$GO_VERSION" | sort -V | head -n1)" != "$REQUIRED_VERSION" ]; then
    echo "❌ Go version $GO_VERSION is too old. Required: $REQUIRED_VERSION+"
    exit 1
fi

echo "✅ Go version $GO_VERSION detected"

# Clean up any existing builds
echo "🧹 Cleaning up previous builds..."
rm -f shiori shiori-simplified

# Download dependencies
echo "📦 Downloading dependencies..."
go mod download
go mod tidy

# Build the application
echo "🔨 Building Shiori..."
go build -ldflags="-s -w -X main.version=simplified -X main.date=$(date -u +%Y%m%d.%H%M%S)" -o shiori main.go

# Check if build was successful
if [ ! -f "shiori" ]; then
    echo "❌ Build failed!"
    exit 1
fi

echo "✅ Build successful!"

# Create data directory if it doesn't exist
mkdir -p data

# Set default port if not specified
PORT=${SHIORI_PORT:-8080}

# Check if user wants in-memory database (fully portable)
if [ "$1" = "--memory" ] || [ "$SHIORI_MEMORY" = "true" ]; then
    echo "🌐 Starting Shiori server in PORTABLE mode with in-memory database on port $PORT..."
    echo "⚠️  WARNING: All data will be lost when server stops!"
    echo "🔗 Web interface will be available at: http://localhost:$PORT"
    echo ""
    echo "Press Ctrl+C to stop the server"
    echo ""

    # Start with in-memory database (fully portable)
    ./shiori server -p $PORT --database-url "sqlite://file::memory:?cache=shared"
else
    echo "🌐 Starting Shiori server in PORTABLE mode on port $PORT..."
    echo "📁 Data will be stored in: $(pwd)/shiori-data/"
    echo "🔗 Web interface will be available at: http://localhost:$PORT"
    echo ""
    echo "💡 Tip: Use '$0 --memory' for fully portable in-memory mode"
    echo "Press Ctrl+C to stop the server"
    echo ""

    # Start in portable mode (data stored alongside executable)
    ./shiori server -p $PORT --portable
fi

#!/bin/bash

# Shiori Test Runner Script
# This script runs all tests on a clean system

set -e

echo "🧪 Starting Shiori Test Suite..."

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

# Download dependencies
echo "📦 Downloading dependencies..."
go mod download
go mod tidy

# Run static analysis
echo "🔍 Running static analysis..."
echo "  - go vet..."
go vet ./...

echo "  - go fmt check..."
if [ -n "$(gofmt -l .)" ]; then
    echo "❌ Code is not properly formatted. Run 'go fmt ./...' to fix."
    gofmt -l .
    exit 1
fi

# Build check
echo "🔨 Checking build..."
go build -o /tmp/shiori-test main.go
rm -f /tmp/shiori-test

# Run tests
echo "🧪 Running tests..."

# Core functionality tests
echo "  - Testing core functionality..."
go test ./internal/core -v -short

# Database tests (SQLite only)
echo "  - Testing database (SQLite)..."
go test ./internal/database -v

# Command tests
echo "  - Testing commands..."
go test ./internal/cmd -v -short

# Web server tests
echo "  - Testing web server..."
go test ./internal/webserver -v

# Configuration tests
echo "  - Testing configuration..."
go test ./internal/config -v

# Model tests
echo "  - Testing models..."
go test ./internal/model -v

# Domain tests
echo "  - Testing domains..."
go test ./internal/domains -v -short

# Run all remaining tests
echo "  - Running remaining tests..."
go test ./internal/... -short

echo ""
echo "✅ All tests passed successfully!"
echo "🎉 Shiori is ready for use!"

# Optional: Build final binary
echo ""
read -p "🔨 Build optimized binary? (y/N): " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo "🔨 Building optimized binary..."
    go build -ldflags="-s -w -X main.version=simplified -X main.date=$(date -u +%Y%m%d.%H%M%S)" -o shiori main.go
    echo "✅ Binary built: ./shiori"
    echo "📏 Size: $(ls -lh shiori | awk '{print $5}')"
fi
#!/bin/bash

set -e

# Build directory
BUILD_DIR="build"
mkdir -p $BUILD_DIR

# Version
VERSION="1.0.0"
BUILD_TIME=$(date -u '+%Y-%m-%d %H:%M:%S UTC')
COMMIT_HASH=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")

# Build flags
LDFLAGS="-s -w -X 'main.Version=$VERSION' -X 'main.BuildTime=$BUILD_TIME' -X 'main.CommitHash=$COMMIT_HASH'"

echo "Building Procman v$VERSION..."

# Build for current platform
echo "Building for $(go env GOOS)/$(go env GOARCH)..."
go build -ldflags="$LDFLAGS" -o $BUILD_DIR/procman ./cmd/procman

# Build for Linux
echo "Building for linux/amd64..."
GOOS=linux GOARCH=amd64 go build -ldflags="$LDFLAGS" -o $BUILD_DIR/procman-linux-amd64 ./cmd/procman

# Build for Windows
echo "Building for windows/amd64..."
GOOS=windows GOARCH=amd64 go build -ldflags="$LDFLAGS" -o $BUILD_DIR/procman-windows-amd64.exe ./cmd/procman

# Build for macOS
echo "Building for darwin/amd64..."
GOOS=darwin GOARCH=amd64 go build -ldflags="$LDFLAGS" -o $BUILD_DIR/procman-darwin-amd64 ./cmd/procman

echo "Build completed! Binaries are in the $BUILD_DIR directory"
ls -la $BUILD_DIR/
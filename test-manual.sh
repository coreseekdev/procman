#!/bin/bash

# Manual test guide for procman daemon

echo "=== Procman Manual Test Guide ==="
echo ""

echo "This script provides step-by-step instructions for manual testing."
echo "Please follow each test case and verify the expected results."
echo ""

# Build instructions
echo "1. Build the procman binary:"
echo "   go build -o procman ./cmd/procman"
echo ""

# Test environment setup
echo "2. Set up test environment:"
echo "   export PROCMAN_PORT=18080"
echo "   export PROCMAN_PID_FILE=/tmp/procman-test/procman.pid"
echo "   export PROCMAN_LOG_FILE=/tmp/procman-test/procman.log"
echo "   mkdir -p /tmp/procman-test"
echo ""

# Basic functionality tests
echo "=== Basic Functionality Tests ==="
echo ""

echo "Test 1: Start daemon"
echo "   Command: ./procman start"
echo "   Expected: Daemon starts, PID file created, port 18080 listening"
echo "   Verify: ps aux | grep procman, cat /tmp/procman-test/procman.pid"
echo ""

echo "Test 2: Check status"
echo "   Command: ./procman status"
echo "   Expected: Shows 'Daemon is running with PID <pid>'"
echo ""

echo "Test 3: Test HTTP endpoints"
echo "   Command: curl http://localhost:18080/"
echo "   Expected: 'Hello World'"
echo ""
echo "   Command: curl http://localhost:18080/health"
echo "   Expected: '{\"status\": \"healthy\"}'"
echo ""

echo "Test 4: Stop daemon"
echo "   Command: ./procman stop"
echo "   Expected: Daemon stops, PID file removed"
echo "   Verify: ./procman status shows 'Daemon is not running'"
echo ""

# Configuration tests
echo "=== Configuration Tests ==="
echo ""

echo "Test 5: Custom port"
echo "   Command: ./procman -port 19090 start"
echo "   Expected: Daemon starts on port 19090"
echo "   Verify: curl http://localhost:19090/"
echo "   Cleanup: ./procman -port 19090 stop"
echo ""

echo "Test 6: Environment variables"
echo "   Command: export PROCMAN_PORT=20000"
echo "   Command: ./procman start"
echo "   Expected: Daemon starts on port 20000"
echo "   Verify: curl http://localhost:20000/"
echo "   Cleanup: ./procman stop; unset PROCMAN_PORT"
echo ""

# Error handling tests
echo "=== Error Handling Tests ==="
echo ""

echo "Test 7: Port conflict"
echo "   Command: python3 -m http.server 18080 &"
echo "   Command: ./procman start"
echo "   Expected: Error about port being in use"
echo "   Cleanup: kill %1; ./procman stop"
echo ""

echo "Test 8: Invalid port"
echo "   Command: ./procman -port 99999 start"
echo "   Expected: Error about invalid port"
echo ""

echo "Test 9: Stop non-running daemon"
echo "   Command: ./procman stop"
echo "   Expected: Error about daemon not running"
echo ""

# Foreground mode tests
echo "=== Foreground Mode Tests ==="
echo ""

echo "Test 10: Run in foreground"
echo "   Command: ./procman run"
echo "   Expected: Daemon runs in foreground"
echo "   Test: In another terminal, curl http://localhost:18080/"
echo "   Cleanup: Press Ctrl+C"
echo ""

# Cross-platform tests
echo "=== Cross-Platform Tests ==="
echo ""

echo "Test 11: Build for different platforms"
echo "   Command: GOOS=linux GOARCH=amd64 go build -o procman-linux ./cmd/procman"
echo "   Command: GOOS=windows GOARCH=amd64 go build -o procman.exe ./cmd/procman"
echo "   Command: GOOS=darwin GOARCH=amd64 go build -o procman-macos ./cmd/procman"
echo "   Expected: Binaries build successfully"
echo ""

echo "=== Manual Test Complete ==="
echo ""
echo "Please verify each test case matches the expected results."
echo "Report any discrepancies or issues found."
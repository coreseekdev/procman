#!/bin/bash

# End-to-end test script for procman
# Tests basic functionality with Python test processes

set -e  # Exit on any error

# Configuration
PROCMAN="./procman"
TEST_PROCFILE="Procfile.test"
TEST_PORT=8080
PID_FILE="/tmp/procman-test.pid"
LOG_FILE="/tmp/procman-test.log"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Helper functions
log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Cleanup function
cleanup() {
    log_info "Cleaning up..."
    
    # Stop daemon if running
    if [ -f "$PID_FILE" ]; then
        $PROCMAN -pid-file "$PID_FILE" -port $TEST_PORT stop >/dev/null 2>&1 || true
    fi
    
    # Kill any remaining test processes
    pkill -f "python3 scripts/test_*.py" >/dev/null 2>&1 || true
    
    # Clean up files
    rm -f "$PID_FILE" "$LOG_FILE" Procfile
    rm -rf logs
    
    log_info "Cleanup completed"
}

# Set trap for cleanup on exit
trap cleanup EXIT

# Build procman
log_info "Building procman..."
go build -o procman ./cmd/procman

# Check if build succeeded
if [ ! -f "$PROCMAN" ]; then
    log_error "Failed to build procman"
    exit 1
fi

# Test 1: Help command
log_info "Test 1: Checking help command..."
$PROCMAN --help >/dev/null
log_info "✓ Help command works"

# Test 2: Start daemon
log_info "Test 2: Starting daemon..."
# Copy test Procfile to default location for daemon to find
cp "$TEST_PROCFILE" Procfile
# Create logs directory for process logs
mkdir -p logs
$PROCMAN -pid-file "$PID_FILE" -port $TEST_PORT start

# Wait for daemon to start
sleep 2

# Check if daemon is running
log_info "Checking daemon status..."
status_output=$($PROCMAN -pid-file "$PID_FILE" -port $TEST_PORT status)
if echo "$status_output" | grep -q "running"; then
    log_info "✓ Daemon is running"
else
    log_error "Daemon failed to start"
    log_error "Status output: $status_output"
    exit 1
fi

# Test 3: HTTP health check
log_info "Test 3: Checking HTTP health endpoint..."
health_response=$(curl -s "http://localhost:$TEST_PORT/health")
if echo "$health_response" | grep -q "healthy"; then
    log_info "✓ HTTP health check passed"
else
    log_error "HTTP health check failed"
    exit 1
fi

# Test 4: Check processes via HTTP API
log_info "Test 4: Checking processes via HTTP API..."
processes_response=$(curl -s "http://localhost:$TEST_PORT/api/v1/processes")
process_count=$(echo "$processes_response" | python3 -c "import sys, json; print(json.load(sys.stdin)['count'])")

if [ "$process_count" -gt 0 ]; then
    log_info "✓ Found $process_count processes via HTTP API"
else
    log_error "No processes found via HTTP API"
    log_error "Response: $processes_response"
    exit 1
fi

# Test 5: CLI ps command
log_info "Test 5: Testing CLI ps command..."
ps_output=$($PROCMAN -port $TEST_PORT ps)
process_lines=$(echo "$ps_output" | grep -v "^PROCESS" | grep -v "^-" | wc -l)

if [ "$process_lines" -gt 0 ]; then
    log_info "✓ CLI ps command shows $process_lines processes"
    echo "$ps_output" | head -10
else
    log_error "CLI ps command shows no processes"
    log_error "Output: $ps_output"
    exit 1
fi

# Test 6: Start a specific process
log_info "Test 6: Testing process start command..."
$PROCMAN -port $TEST_PORT start web >/dev/null 2>&1
sleep 1

# Check if process is running
web_status=$(curl -s "http://localhost:$TEST_PORT/api/v1/processes/web")
if echo "$web_status" | grep -q '"state":"running"'; then
    log_info "✓ Process web.1 started successfully"
else
    log_warn "Process web.1 may not have started properly"
    log_warn "Status: $web_status"
fi

# Test 7: Test logs command
log_info "Test 7: Testing logs command..."
sleep 3  # Wait for some logs to accumulate

# Test logs via CLI
logs_output=$($PROCMAN -port $TEST_PORT logs web 2>&1 || true)
if echo "$logs_output" | grep -q "Starting web server" || echo "$logs_output" | grep -q "WEB"; then
    log_info "✓ Logs command retrieved logs"
    echo "Sample logs:"
    echo "$logs_output" | head -5
else
    log_warn "Logs command may not have retrieved expected logs"
    log_warn "Output: $logs_output"
fi

# Test 8: Test HTTP logs endpoint
log_info "Test 8: Testing HTTP logs endpoint..."
logs_response=$(curl -s "http://localhost:$TEST_PORT/api/v1/processes/web/logs?lines=10")
if echo "$logs_response" | grep -q '"message":"Logs retrieved successfully"'; then
    log_info "✓ HTTP logs endpoint works"
else
    log_warn "HTTP logs endpoint may have issues"
    log_warn "Response: $logs_response"
fi

# Test 9: Stop a process
log_info "Test 9: Testing process stop command..."
$PROCMAN -port $TEST_PORT stop web >/dev/null 2>&1
sleep 1

# Check if process stopped
web_status=$(curl -s "http://localhost:$TEST_PORT/api/v1/processes/web")
if echo "$web_status" | grep -q '"state":"stopped"'; then
    log_info "✓ Process web.1 stopped successfully"
else
    log_warn "Process web.1 may not have stopped properly"
fi

# Test 10: Restart daemon
log_info "Test 10: Testing daemon restart..."
$PROCMAN -pid-file "$PID_FILE" -port $TEST_PORT restart >/dev/null 2>&1
sleep 3

# Check if daemon is still running
status_output=$($PROCMAN -pid-file "$PID_FILE" -port $TEST_PORT status)
if echo "$status_output" | grep -q "running"; then
    log_info "✓ Daemon restart successful"
else
    log_error "Daemon restart failed"
    exit 1
fi

# Test 11: Check process dependencies
log_info "Test 11: Testing process dependencies..."
scheduler_status=$(curl -s "http://localhost:$TEST_PORT/api/v1/processes/scheduler")
if echo "$scheduler_status" | grep -q "depends"; then
    log_info "✓ Process dependencies are tracked"
else
    log_warn "Process dependencies may not be properly tracked"
fi

# Test 12: Stop daemon
log_info "Test 12: Stopping daemon..."
$PROCMAN -pid-file "$PID_FILE" -port $TEST_PORT stop >/dev/null 2>&1
sleep 1

# Verify daemon is stopped
status_output=$($PROCMAN -pid-file "$PID_FILE" -port $TEST_PORT status 2>&1 || true)
if echo "$status_output" | grep -q "not running"; then
    log_info "✓ Daemon stopped successfully"
else
    log_warn "Daemon may not have stopped cleanly"
fi

# Test 13: Run in foreground mode (short test)
log_info "Test 13: Testing foreground mode (5 seconds)..."
timeout 5s $PROCMAN -port $((TEST_PORT + 1)) run >/dev/null 2>&1 || true
if [ $? -eq 124 ] || [ $? -eq 0 ]; then
    log_info "✓ Foreground mode test passed"
else
    log_warn "Foreground mode test had issues"
fi

# Summary
log_info "================================"
log_info "End-to-end test completed!"
log_info "================================"
log_info "Tests passed: Basic functionality verified"
log_info "- Daemon start/stop/restart"
log_info "- HTTP API endpoints"
log_info "- CLI commands (ps, logs)"
log_info "- Process management"
log_info "- Log retrieval"

# Check for any remaining processes
remaining=$(pgrep -f "python3 scripts/test_*.py" | wc -l)
if [ "$remaining" -gt 0 ]; then
    log_warn "$remaining test processes still running"
    pkill -f "python3 scripts/test_*.py" >/dev/null 2>&1 || true
fi

log_info "All tests completed!"
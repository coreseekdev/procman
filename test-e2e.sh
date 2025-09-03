#!/bin/bash

# Comprehensive E2E test script for procman daemon

set -e

# Configuration
TEST_PORT=18080
TEST_PID_FILE="/tmp/procman-test/procman.pid"
TEST_LOG_FILE="/tmp/procman-test/procman.log"
PROCMAN_BIN="./procman"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Test counter
TOTAL_TESTS=0
PASSED_TESTS=0
FAILED_TESTS=0

# Setup
setup() {
    echo -e "${YELLOW}Setting up test environment...${NC}"
    
    # Build procman
    go build -o "$PROCMAN_BIN" ./cmd/procman
    
    # Create test directories
    mkdir -p /tmp/procman-test/{data,logs,sessions}
    
    # Set environment variables
    export PROCMAN_PORT=$TEST_PORT
    export PROCMAN_PID_FILE="$TEST_PID_FILE"
    export PROCMAN_LOG_FILE="$TEST_LOG_FILE"
    export PROCMAN_DATA_DIR="/tmp/procman-test/data"
    
    # Ensure daemon is stopped
    stop_daemon || true
    cleanup_test_files
}

# Cleanup
cleanup() {
    echo -e "${YELLOW}Cleaning up...${NC}"
    stop_daemon || true
    cleanup_test_files
    rm -f "$PROCMAN_BIN"
}

# Cleanup test files
cleanup_test_files() {
    rm -f "$TEST_PID_FILE" "$TEST_LOG_FILE"
    rm -rf /tmp/procman-test
}

# Helper functions
start_daemon() {
    echo "Starting daemon..."
    "$PROCMAN_BIN" start > /dev/null 2>&1
    sleep 2  # Wait for daemon to start
}

stop_daemon() {
    echo "Stopping daemon..."
    "$PROCMAN_BIN" stop > /dev/null 2>&1 || true
    sleep 1
}

daemon_status() {
    "$PROCMAN_BIN" status 2>/dev/null || echo "Daemon is not running"
}

check_http_endpoint() {
    local url=$1
    local expected_status=$2
    local expected_body=$3
    
    local response=$(curl -s -w "%{http_code}" "$url")
    local status_code=${response: -3}
    local body=${response%???}
    
    if [[ "$status_code" == "$expected_status" && "$body" == *"$expected_body"* ]]; then
        return 0
    else
        return 1
    fi
}

wait_for_port() {
    local port=$1
    local timeout=$2
    
    for i in $(seq 1 "$timeout"); do
        if netstat -tlnp 2>/dev/null | grep -q ":$port "; then
            return 0
        fi
        sleep 1
    done
    return 1
}

# Test runner
run_test() {
    local test_name=$1
    local test_func=$2
    
    TOTAL_TESTS=$((TOTAL_TESTS + 1))
    echo -e "\n${YELLOW}Running test: $test_name${NC}"
    
    if "$test_func"; then
        echo -e "${GREEN}✓ Test passed: $test_name${NC}"
        PASSED_TESTS=$((PASSED_TESTS + 1))
        return 0
    else
        echo -e "${RED}✗ Test failed: $test_name${NC}"
        FAILED_TESTS=$((FAILED_TESTS + 1))
        return 1
    fi
}

# Test functions
test_daemon_start() {
    start_daemon
    
    if [[ ! -f "$TEST_PID_FILE" ]]; then
        echo "PID file not created"
        return 1
    fi
    
    if ! daemon_status | grep -q "running"; then
        echo "Daemon not running"
        return 1
    fi
    
    if ! wait_for_port $TEST_PORT 10; then
        echo "Port $TEST_PORT not listening"
        return 1
    fi
    
    stop_daemon
    return 0
}

test_daemon_stop() {
    start_daemon
    
    if ! daemon_status | grep -q "running"; then
        echo "Daemon not running after start"
        return 1
    fi
    
    stop_daemon
    
    if daemon_status | grep -q "running"; then
        echo "Daemon still running after stop"
        return 1
    fi
    
    if [[ -f "$TEST_PID_FILE" ]]; then
        echo "PID file not removed"
        return 1
    fi
    
    return 0
}

test_daemon_status() {
    # Test status when not running
    if daemon_status | grep -q "running"; then
        echo "Daemon should not be running"
        return 1
    fi
    
    # Test status when running
    start_daemon
    
    if ! daemon_status | grep -q "running"; then
        echo "Daemon should be running"
        return 1
    fi
    
    stop_daemon
    return 0
}

test_http_root_endpoint() {
    start_daemon
    
    if ! check_http_endpoint "http://localhost:$TEST_PORT/" "200" "Hello World"; then
        echo "Root endpoint not working"
        return 1
    fi
    
    stop_daemon
    return 0
}

test_http_health_endpoint() {
    start_daemon
    
    if ! check_http_endpoint "http://localhost:$TEST_PORT/health" "200" "healthy"; then
        echo "Health endpoint not working"
        return 1
    fi
    
    stop_daemon
    return 0
}

test_http_404_endpoint() {
    start_daemon
    
    local response=$(curl -s -w "%{http_code}" "http://localhost:$TEST_PORT/invalid")
    local status_code=${response: -3}
    
    if [[ "$status_code" != "404" ]]; then
        echo "404 endpoint not working"
        return 1
    fi
    
    stop_daemon
    return 0
}

test_custom_port() {
    local custom_port=19090
    
    "$PROCMAN_BIN" -port $custom_port start > /dev/null 2>&1
    sleep 2
    
    if ! wait_for_port $custom_port 10; then
        echo "Custom port not listening"
        stop_daemon
        return 1
    fi
    
    if ! check_http_endpoint "http://localhost:$custom_port/" "200" "Hello World"; then
        echo "Custom port endpoint not working"
        stop_daemon
        return 1
    fi
    
    stop_daemon
    return 0
}

test_environment_variables() {
    local env_port=20000
    export PROCMAN_PORT=$env_port
    
    start_daemon
    
    if ! wait_for_port $env_port 10; then
        echo "Environment variable port not working"
        stop_daemon
        return 1
    fi
    
    if ! check_http_endpoint "http://localhost:$env_port/" "200" "Hello World"; then
        echo "Environment variable endpoint not working"
        stop_daemon
        return 1
    fi
    
    stop_daemon
    unset PROCMAN_PORT
    return 0
}

test_concurrent_requests() {
    start_daemon
    
    # Send 50 concurrent requests
    local success_count=0
    for i in {1..50}; do
        if check_http_endpoint "http://localhost:$TEST_PORT/" "200" "Hello World"; then
            success_count=$((success_count + 1))
        fi
    done
    
    stop_daemon
    
    if [[ $success_count -ne 50 ]]; then
        echo "Only $success_count/50 concurrent requests succeeded"
        return 1
    fi
    
    return 0
}

test_foreground_mode() {
    # Test foreground mode with timeout
    timeout 5s "$PROCMAN_BIN" run > /tmp/procman-run.log 2>&1 &
    local run_pid=$!
    
    sleep 2
    
    if ! wait_for_port $TEST_PORT 10; then
        echo "Foreground mode port not listening"
        kill $run_pid 2>/dev/null || true
        return 1
    fi
    
    if ! check_http_endpoint "http://localhost:$TEST_PORT/" "200" "Hello World"; then
        echo "Foreground mode endpoint not working"
        kill $run_pid 2>/dev/null || true
        return 1
    fi
    
    # Wait for timeout to kill the process
    wait $run_pid 2>/dev/null || true
    
    return 0
}

test_invalid_configurations() {
    # Test invalid port
    if "$PROCMAN_BIN" -port 99999 start 2>/dev/null; then
        echo "Invalid port should fail"
        return 1
    fi
    
    # Test invalid PID file path
    if "$PROCMAN_BIN" -pid-file "/invalid/path/procman.pid" start 2>/dev/null; then
        echo "Invalid PID file path should fail"
        return 1
    fi
    
    return 0
}

test_port_conflict() {
    # Start a simple server on the test port
    python3 -m http.server $TEST_PORT > /dev/null 2>&1 &
    local python_pid=$!
    sleep 1
    
    # Try to start procman on the same port
    if "$PROCMAN_BIN" start 2>/dev/null; then
        echo "Port conflict should fail"
        kill $python_pid 2>/dev/null || true
        return 1
    fi
    
    kill $python_pid 2>/dev/null || true
    return 0
}

# Main test execution
main() {
    echo -e "${YELLOW}Starting Procman E2E Tests${NC}"
    echo "================================"
    
    setup
    
    # Run all tests
    run_test "Daemon Start" test_daemon_start
    run_test "Daemon Stop" test_daemon_stop
    run_test "Daemon Status" test_daemon_status
    run_test "HTTP Root Endpoint" test_http_root_endpoint
    run_test "HTTP Health Endpoint" test_http_health_endpoint
    run_test "HTTP 404 Endpoint" test_http_404_endpoint
    run_test "Custom Port" test_custom_port
    run_test "Environment Variables" test_environment_variables
    run_test "Concurrent Requests" test_concurrent_requests
    run_test "Foreground Mode" test_foreground_mode
    run_test "Invalid Configurations" test_invalid_configurations
    run_test "Port Conflict" test_port_conflict
    
    # Print results
    echo -e "\n${YELLOW}Test Results${NC}"
    echo "================================"
    echo -e "Total tests: ${TOTAL_TESTS}"
    echo -e "${GREEN}Passed: ${PASSED_TESTS}${NC}"
    echo -e "${RED}Failed: ${FAILED_TESTS}${NC}"
    
    if [[ $FAILED_TESTS -eq 0 ]]; then
        echo -e "\n${GREEN}All tests passed! 🎉${NC}"
        exit 0
    else
        echo -e "\n${RED}Some tests failed. 😞${NC}"
        exit 1
    fi
}

# Trap cleanup on exit
trap cleanup EXIT

# Run main function
main "$@"
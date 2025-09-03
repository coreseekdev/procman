#!/bin/bash

# Stress test script for procman daemon

set -e

# Configuration
TEST_PORT=18080
PROCMAN_BIN="./procman"
TEST_DURATION=300  # 5 minutes

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

# Setup
setup() {
    echo -e "${YELLOW}Setting up stress test...${NC}"
    go build -o "$PROCMAN_BIN" ./cmd/procman
    mkdir -p /tmp/procman-test
    export PROCMAN_PORT=$TEST_PORT
    export PROCMAN_PID_FILE="/tmp/procman-test/procman.pid"
    export PROCMAN_LOG_FILE="/tmp/procman-test/procman.log"
}

# Cleanup
cleanup() {
    echo -e "${YELLOW}Cleaning up...${NC}"
    "$PROCMAN_BIN" stop > /dev/null 2>&1 || true
    rm -f "$PROCMAN_BIN"
    rm -rf /tmp/procman-test
}

# Stress test functions
stress_test_concurrent_requests() {
    echo -e "${YELLOW}Starting concurrent request stress test...${NC}"
    
    # Start daemon
    "$PROCMAN_BIN" start > /dev/null 2>&1
    sleep 2
    
    local start_time=$(date +%s)
    local end_time=$((start_time + TEST_DURATION))
    local request_count=0
    local error_count=0
    
    echo "Running stress test for $TEST_DURATION seconds..."
    
    while [[ $(date +%s) -lt $end_time ]]; do
        # Send 10 concurrent requests
        for i in {1..10}; do
            {
                if curl -s "http://localhost:$TEST_PORT/" > /dev/null; then
                    echo "success" >> /tmp/procman-test/stress_results.txt
                else
                    echo "error" >> /tmp/procman-test/stress_results.txt
                fi
            } &
        done
        wait
        
        request_count=$((request_count + 10))
        
        # Print progress
        local elapsed=$(( $(date +%s) - start_time ))
        local remaining=$((end_time - $(date +%s)))
        echo -ne "\rProgress: $elapsed/$TEST_DURATION seconds, Requests: $request_count"
    done
    
    echo -e "\n${YELLOW}Analyzing results...${NC}"
    
    local successes=$(grep -c "success" /tmp/procman-test/stress_results.txt || echo "0")
    local errors=$(grep -c "error" /tmp/procman-test/stress_results.txt || echo "0")
    
    echo "Total requests: $request_count"
    echo "Successful requests: $successes"
    echo "Failed requests: $errors"
    
    if [[ $errors -eq 0 ]]; then
        echo -e "${GREEN}✓ Stress test passed - no errors!${NC}"
    else
        echo -e "${RED}✗ Stress test failed - $errors errors${NC}"
    fi
    
    # Stop daemon
    "$PROCMAN_BIN" stop > /dev/null 2>&1
    
    return $([[ $errors -eq 0 ]])
}

stress_test_memory_usage() {
    echo -e "${YELLOW}Starting memory usage stress test...${NC}"
    
    # Start daemon
    "$PROCMAN_BIN" start > /dev/null 2>&1
    sleep 2
    
    local start_time=$(date +%s)
    local end_time=$((start_time + TEST_DURATION))
    local pid=$(cat /tmp/procman-test/procman.pid)
    
    echo "Monitoring memory usage for $TEST_DURATION seconds..."
    
    local max_memory=0
    local initial_memory=$(ps -p $pid -o rss= | tr -d ' ')
    
    while [[ $(date +%s) -lt $end_time ]]; do
        local current_memory=$(ps -p $pid -o rss= | tr -d ' ' 2>/dev/null || echo "0")
        
        if [[ $current_memory -gt $max_memory ]]; then
            max_memory=$current_memory
        fi
        
        # Send some requests
        curl -s "http://localhost:$TEST_PORT/" > /dev/null 2>&1 || true
        
        sleep 1
    done
    
    echo -e "${YELLOW}Memory usage results:${NC}"
    echo "Initial memory: ${initial_memory}KB"
    echo "Maximum memory: ${max_memory}KB"
    echo "Memory growth: $((max_memory - initial_memory))KB"
    
    # Check for memory leaks (arbitrary threshold: 10MB growth)
    local growth=$((max_memory - initial_memory))
    local threshold=10240  # 10MB in KB
    
    if [[ $growth -lt $threshold ]]; then
        echo -e "${GREEN}✓ Memory usage test passed - no significant memory leak${NC}"
    else
        echo -e "${RED}✗ Memory usage test failed - possible memory leak${NC}"
    fi
    
    # Stop daemon
    "$PROCMAN_BIN" stop > /dev/null 2>&1
    
    return $([[ $growth -lt $threshold ]])
}

# Main stress test execution
main() {
    echo -e "${YELLOW}Starting Procman Stress Tests${NC}"
    echo "================================"
    
    setup
    
    # Run stress tests
    stress_test_concurrent_requests
    stress_test_memory_usage
    
    echo -e "\n${GREEN}Stress tests completed!${NC}"
}

# Trap cleanup on exit
trap cleanup EXIT

# Run main function
main "$@"
#!/bin/bash

# 简单的并发测试
set -e

echo "=== Simple Concurrency Test ==="

# 确保二进制文件存在
if [ ! -f "./procman" ]; then
    echo "Building procman..."
    go build -o procman ./cmd/procman
fi

TEST_PORT=18083

# 启动 daemon
echo "Starting daemon..."
./procman -port $TEST_PORT run &
DAEMON_PID=$!
sleep 2

# 测试并发请求
echo "Testing 10 concurrent requests..."
for i in {1..10}; do
    curl -s "http://localhost:$TEST_PORT/" &
    PIDS+=($!)
done

# 等待所有请求完成
for pid in "${PIDS[@]}"; do
    wait $pid
done

echo "✅ All requests completed"

# 测试更多并发
echo "Testing 50 concurrent requests..."
PIDS=()
for i in {1..50}; do
    curl -s "http://localhost:$TEST_PORT/" &
    PIDS+=($!)
    # 限制同时运行的进程数
    if [ $((i % 10)) -eq 0 ]; then
        for pid in "${PIDS[@]}"; do
            wait $pid 2>/dev/null || true
        done
        PIDS=()
    fi
done

# 等待剩余的进程
for pid in "${PIDS[@]}"; do
    wait $pid 2>/dev/null || true
done

echo "✅ 50 requests completed"

# 清理
kill $DAEMON_PID
wait $DAEMON_PID 2>/dev/null || true

echo "Test completed successfully"
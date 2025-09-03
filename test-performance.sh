#!/bin/bash

# 性能分析测试
echo "=== Performance Analysis ==="

# 确保二进制文件存在
if [ ! -f "./procman" ]; then
    echo "Building procman..."
    go build -o procman ./cmd/procman
fi

TEST_PORT=18086

# 启动 daemon
echo "Starting daemon..."
./procman -port $TEST_PORT run &
DAEMON_PID=$!
sleep 2

# 测试 1: 单线程性能
echo "Test 1: Single-threaded performance"
START=$(date +%s %N)
for i in {1..100}; do
    curl -s "http://localhost:$TEST_PORT/" > /dev/null
done
END=$(date +%s %N)

# 计算耗时（秒）
ELAPSED=$(echo "$END - $START" | bc -l)
RPS=$(echo "scale=2; 100 / $ELAPSED" | bc -l)

echo "100 requests in $ELAPSED seconds"
echo "Single-threaded RPS: $RPS"

# 测试 2: 并发性能 (使用 xargs)
echo "Test 2: Concurrent performance with xargs"
START=$(date +%s %N)
seq 1 100 | xargs -P 10 -I {} curl -s "http://localhost:$TEST_PORT/" > /dev/null
END=$(date +%s %N)

ELAPSED=$(echo "$END - $START" | bc -l)
RPS=$(echo "scale=2; 100 / $ELAPSED" | bc -l)

echo "100 concurrent requests in $ELAPSED seconds"
echo "Concurrent RPS: $RPS"

# 测试 3: 使用 ab (Apache Bench) 如果可用
if command -v ab &> /dev/null; then
    echo "Test 3: Apache Bench test"
    ab -n 1000 -c 10 "http://localhost:$TEST_PORT/" 2>&1 | grep "Requests per second"
fi

# 清理
kill $DAEMON_PID 2>/dev/null || true
wait $DAEMON_PID 2>/dev/null || true

echo "Analysis complete"
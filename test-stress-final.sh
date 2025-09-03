#!/bin/bash

# 简化的压力测试
echo "=== Simple Stress Test ==="

# 确保二进制文件存在
if [ ! -f "./procman" ]; then
    echo "Building procman..."
    go build -o procman ./cmd/procman
fi

TEST_PORT=18085

# 启动 daemon
echo "Starting daemon..."
./procman -port $TEST_PORT run &
DAEMON_PID=$!
sleep 2

# 测试请求
echo "Testing requests..."
COUNT=0
SUCCESS=0
START=$(date +%s)

# 10秒内发送尽可能多的请求
while [ $(($(date +%s) - START)) -lt 10 ]; do
    if curl -s "http://localhost:$TEST_PORT/" > /dev/null; then
        SUCCESS=$((SUCCESS + 1))
    fi
    COUNT=$((COUNT + 1))
done

echo ""
echo "Results:"
echo "Total requests: $COUNT"
echo "Successful: $SUCCESS"
echo "Success rate: $((SUCCESS * 100 / COUNT))%"

# 清理
kill $DAEMON_PID 2>/dev/null || true
wait $DAEMON_PID 2>/dev/null || true

echo "Test completed"
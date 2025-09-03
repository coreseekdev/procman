#!/bin/bash

# 诊断死锁问题的测试脚本
set -e

echo "=== Procman Deadlock Diagnosis ==="

# 确保二进制文件存在
if [ ! -f "./procman" ]; then
    echo "Building procman..."
    go build -o procman ./cmd/procman
fi

# 测试配置
TEST_PORT=18082

# 启动 daemon
echo "Starting daemon on port $TEST_PORT..."
./procman -port $TEST_PORT run &
DAEMON_PID=$!
sleep 2

echo "Daemon PID: $DAEMON_PID"

# 测试 1: 单个请求
echo "Test 1: Single request"
time curl -s "http://localhost:$TEST_PORT/"
echo

# 测试 2: 少量并发 (5个)
echo "Test 2: Low concurrency (5)"
for i in {1..5}; do
    curl -s "http://localhost:$TEST_PORT/" &
done
wait
echo "✅ Low concurrency test completed"

# 测试 3: 中等并发 (20个)
echo "Test 3: Medium concurrency (20)"
for i in {1..20}; do
    curl -s "http://localhost:$TEST_PORT/" &
    if [ $((i % 5)) -eq 0 ]; then
        wait
    fi
done
wait
echo "✅ Medium concurrency test completed"

# 测试 4: 监控连接数
echo "Test 4: Monitoring connections"
netstat -an | grep ":$TEST_PORT" | grep ESTABLISHED | wc -l

# 测试 5: 检查进程状态
echo "Test 5: Process status"
ps -p $DAEMON_PID -o pid,ppid,cmd,stat

# 清理
kill $DAEMON_PID
wait $DAEMON_PID 2>/dev/null || true

echo "Diagnosis complete"
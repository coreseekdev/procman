#!/bin/bash

# 压力测试脚本
set -e

echo "=== Procman Stress Test ==="

# 确保二进制文件存在
if [ ! -f "./procman" ]; then
    echo "Building procman..."
    go build -o procman ./cmd/procman
fi

# 测试配置
TEST_PORT=18081
CONCURRENT_REQUESTS=50
TEST_DURATION=30  # seconds

# 启动 daemon
echo "Starting daemon on port $TEST_PORT..."
./procman -port $TEST_PORT run &
DAEMON_PID=$!
sleep 2

# 检查 daemon 是否运行
if ! kill -0 $DAEMON_PID 2>/dev/null; then
    echo "❌ Failed to start daemon"
    exit 1
fi

echo "✅ Daemon started (PID: $DAEMON_PID)"

# 并发请求测试
echo "Running $CONCURRENT_REQUESTS concurrent requests for $TEST_DURATION seconds..."

# 创建临时文件来收集结果
TEMP_FILE=$(mktemp)

# 使用 GNU parallel 或 xargs 进行并发测试
for i in $(seq 1 $CONCURRENT_REQUESTS); do
    (
        for j in $(seq 1 $TEST_DURATION); do
            # 随机选择端点
            if [ $((RANDOM % 2)) -eq 0 ]; then
                curl -s "http://localhost:$TEST_PORT/" > /dev/null
            else
                curl -s "http://localhost:$TEST_PORT/health" > /dev/null
            fi
            sleep 0.1
        done
        echo "Worker $i completed" >> "$TEMP_FILE"
    ) &
done

# 等待所有后台任务完成
wait

# 统计结果
COMPLETED_WORKERS=$(wc -l < "$TEMP_FILE")
echo "✅ $COMPLETED_WORKERS/$CONCURRENT_REQUESTS workers completed successfully"

# 内存使用检查
echo "Checking memory usage..."
RSS=$(ps -o rss= -p $DAEMON_PID)
echo "Daemon RSS: $RSS KB"

# 最终测试
echo "Running final health check..."
if curl -s "http://localhost:$TEST_PORT/health" | grep -q "healthy"; then
    echo "✅ Daemon still responsive after stress test"
else
    echo "❌ Daemon became unresponsive"
fi

# 清理
kill $DAEMON_PID
wait $DAEMON_PID 2>/dev/null || true
rm -f "$TEMP_FILE"

echo ""
echo "=== Stress Test Complete ==="
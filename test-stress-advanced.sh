#!/bin/bash

# 高级压力测试脚本
set -e

echo "=== Advanced Stress Test ==="

# 确保二进制文件存在
if [ ! -f "./procman" ]; then
    echo "Building procman..."
    go build -o procman ./cmd/procman
fi

TEST_PORT=18084
DURATION=20  # 减少测试时间
CONCURRENT=30  # 减少并发数

# 启动 daemon
echo "Starting daemon on port $TEST_PORT..."
./procman -port $TEST_PORT run &
DAEMON_PID=$!
sleep 2

# 记录开始时间
START_TIME=$(date +%s)
END_TIME=$((START_TIME + DURATION))

echo "Running stress test for $DURATION seconds with $CONCURRENT concurrent workers..."

# 创建结果文件
SUCCESS_FILE=$(mktemp)
FAILED_FILE=$(mktemp)

# 启动监控
(
    while [ $(date +%s) -lt $END_TIME ]; do
        MEMORY=$(ps -o rss= -p $DAEMON_PID 2>/dev/null || echo 0)
        CONNECTIONS=$(netstat -an 2>/dev/null | grep ":$TEST_PORT" | grep ESTABLISHED | wc -l)
        echo "$(date +%H:%M:%S) - Memory: ${MEMORY}KB, Connections: $CONNECTIONS"
        sleep 1
    done
) &

# 运行压力测试
while [ $(date +%s) -lt $END_TIME ]; do
    # 控制并发数
    JOB_COUNT=$(jobs -r | wc -l)
    if [ $JOB_COUNT -lt $CONCURRENT ]; then
        (
            # 随机选择端点
            if [ $((RANDOM % 2)) -eq 0 ]; then
                RESPONSE=$(curl -s -w "%{http_code}" "http://localhost:$TEST_PORT/" -o /dev/null)
            else
                RESPONSE=$(curl -s -w "%{http_code}" "http://localhost:$TEST_PORT/health" -o /dev/null)
            fi
            
            if [ "$RESPONSE" = "200" ]; then
                echo "1" >> "$SUCCESS_FILE"
            else
                echo "$RESPONSE" >> "$FAILED_FILE"
            fi
        ) &
    else
        sleep 0.01
    fi
done

# 等待所有请求完成
wait

# 统计结果
SUCCESS_COUNT=$(wc -l < "$SUCCESS_FILE" 2>/dev/null || echo 0)
FAILED_COUNT=$(wc -l < "$FAILED_FILE" 2>/dev/null || echo 0)

echo ""
echo "=== Stress Test Results ==="
echo "✅ Successful requests: $SUCCESS_COUNT"
echo "❌ Failed requests: $FAILED_COUNT"
echo "📊 Success rate: $(echo "scale=2; $SUCCESS_COUNT * 100 / ($SUCCESS_COUNT + $FAILED_COUNT)" | bc -l)%"

# 检查 daemon 是否还在运行
if kill -0 $DAEMON_PID 2>/dev/null; then
    echo "✅ Daemon is still running"
    
    # 最终健康检查
    FINAL_HEALTH=$(curl -s -w "%{http_code}" "http://localhost:$TEST_PORT/health" -o /dev/null)
    if [ "$FINAL_HEALTH" = "200" ]; then
        echo "✅ Final health check passed"
    else
        echo "❌ Final health check failed"
    fi
else
    echo "❌ Daemon has crashed"
fi

# 清理
kill $DAEMON_PID 2>/dev/null || true
wait $DAEMON_PID 2>/dev/null || true
rm -f "$SUCCESS_FILE" "$FAILED_FILE"

echo "Stress test completed"
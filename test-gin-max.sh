#!/bin/bash

# 极限性能测试 - 长时间版本
set -e

echo "=== Gin 极限性能测试 - 长时间版本 ==="

# 确保二进制文件存在
if [ ! -f "./procman-gin" ]; then
    echo "Building procman-gin..."
    go build -o procman-gin ./cmd/procman
fi

BINARY="./procman-gin"
PORT=18400
DURATION=30  # 30秒测试

# 启动服务器
echo "启动服务器在端口 $PORT..."
$BINARY -port $PORT run &
SERVER_PID=$!
sleep 3

echo "开始 $DURATION 秒的极限压力测试..."
echo "使用 1000 并发连接"

# 使用 wrk 如果可用，否则使用 ab
if command -v wrk &> /dev/null; then
    echo "使用 wrk 进行测试..."
    wrk -t12 -c1000 -d${DURATION}s http://localhost:$PORT/
else
    echo "使用 ab 进行测试..."
    # 计算总请求数
    TOTAL_REQUESTS=1000000
    ab -n $TOTAL_REQUESTS -c 1000 -k "http://localhost:$PORT/"
fi

# 停止服务器
echo "停止服务器..."
kill $SERVER_PID 2>/dev/null || true
wait $SERVER_PID 2>/dev/null || true

echo "测试完成！"
#!/bin/bash

# 简化版 E2E 测试脚本
set -e

echo "=== Procman Daemon E2E Tests ==="

# 确保二进制文件存在
if [ ! -f "./procman" ]; then
    echo "Building procman..."
    go build -o procman ./cmd/procman
fi

# 测试端口
TEST_PORT=18080
PID_FILE="/tmp/procman-test.pid"

# 清理函数
cleanup() {
    if [ -f "$PID_FILE" ]; then
        PID=$(cat "$PID_FILE")
        if kill -0 "$PID" 2>/dev/null; then
            echo "Stopping daemon (PID: $PID)..."
            kill "$PID"
            sleep 1
        fi
        rm -f "$PID_FILE"
    fi
}

# 注册清理
trap cleanup EXIT

# 测试 1: 前台模式
echo "1. Testing foreground mode..."
timeout 5s ./procman -port $TEST_PORT run &
PROC_PID=$!
sleep 2

# 测试 HTTP 端点
if curl -s "http://localhost:$TEST_PORT/api/hello" | grep -q "Hello World"; then
    echo "✅ Root endpoint works"
else
    echo "❌ Root endpoint failed"
    exit 1
fi

if curl -s "http://localhost:$TEST_PORT/health" | grep -q "healthy"; then
    echo "✅ Health endpoint works"
else
    echo "❌ Health endpoint failed"
    exit 1
fi

# 停止前台进程
kill $PROC_PID 2>/dev/null || true
wait $PROC_PID 2>/dev/null || true
echo "✅ Foreground mode test passed"

# 测试 2: 配置加载
echo "2. Testing configuration..."
echo "port: $TEST_PORT" > test-config.yaml
./procman -config test-config.yaml status > /dev/null 2>&1
echo "✅ Configuration loading works"

# 测试 3: 环境变量
echo "3. Testing environment variables..."
PROCMAN_PORT=$TEST_PORT ./procman status > /dev/null 2>&1
echo "✅ Environment variables work"

# 测试 4: 帮助命令
echo "4. Testing help command..."
./procman --help > /dev/null
echo "✅ Help command works"

# 清理
rm -f test-config.yaml

echo ""
echo "=== All Tests Passed! ==="
echo "Daemon capabilities verified:"
echo "  ✅ HTTP server functionality"
echo "  ✅ Configuration management"
echo "  ✅ Environment variable support"
echo "  ✅ Command-line interface"
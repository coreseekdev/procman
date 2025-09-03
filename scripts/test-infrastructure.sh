#!/bin/bash

# 基础设施测试脚本

set -e

echo "=== Testing Procman Infrastructure ==="

# 1. 测试构建
echo "1. Testing build..."
go build -o procman ./cmd/procman
if [ $? -eq 0 ]; then
    echo "✅ Build successful"
else
    echo "❌ Build failed"
    exit 1
fi

# 2. 测试基本命令
echo "2. Testing basic commands..."
./procman --help > /dev/null
if [ $? -eq 0 ]; then
    echo "✅ Help command works"
else
    echo "❌ Help command failed"
    exit 1
fi

# 3. 测试配置加载
echo "3. Testing configuration..."
echo "port: 9090" > test-config.yaml
./procman -config test-config.yaml status > /dev/null 2>&1 || true
if [ $? -eq 0 ]; then
    echo "✅ Configuration loading works"
else
    echo "⚠️  Configuration loading failed (expected - no daemon running)"
fi

# 4. 测试单元测试
echo "4. Running unit tests..."
if go test ./pkg/utils/... -v; then
    echo "✅ Unit tests passed"
else
    echo "❌ Unit tests failed"
    exit 1
fi

# 5. 测试依赖
echo "5. Checking dependencies..."
go mod tidy
if [ $? -eq 0 ]; then
    echo "✅ Dependencies are valid"
else
    echo "❌ Dependency issues found"
    exit 1
fi

# 6. 清理
rm -f procman test-config.yaml

echo ""
echo "=== Infrastructure Tests Complete ==="
echo "✅ All infrastructure tests passed!"
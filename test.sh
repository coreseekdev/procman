#!/bin/bash

# 测试脚本 - 在有正确的Go环境时运行

echo "=== Procman 项目测试 ==="
echo ""

# 检查Go版本
echo "Go版本:"
go version
echo ""

# 检查模块
echo "Go模块:"
cat go.mod
echo ""

# 尝试构建
echo "构建项目..."
if go build -o procman ./cmd/procman; then
    echo "✅ 构建成功!"
    
    # 测试帮助命令
    echo ""
    echo "测试帮助命令:"
    ./procman --help
    
    # 测试运行模式（5秒后停止）
    echo ""
    echo "测试运行模式（5秒）:"
    timeout 5s ./procman run &
    sleep 2
    curl -s http://localhost:8080/ || echo "无法连接（可能还在启动）"
    sleep 3
    echo ""
    
    echo "=== 测试完成 ==="
else
    echo "❌ 构建失败"
    echo "请检查Go环境配置"
fi
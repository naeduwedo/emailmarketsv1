#!/bin/bash
# 启动AideCMS后端服务

echo "========================================"
echo "启动AideCMS后端服务"
echo "========================================"
echo

# 检查go.mod是否存在
if [ ! -f "go.mod" ]; then
    echo "错误: 未找到go.mod文件"
    echo "请确保在backend目录中运行此脚本"
    exit 1
fi

# 设置环境变量
export CSS_ENABLED=${CSS_ENABLED:-false}
export GOPATH=${GOPATH:-$HOME/go}
export GOBIN=${GOBIN:-$GOPATH/bin}

echo "检查环境变量..."
echo "CSS_ENABLED=$CSS_ENABLED"
echo

echo "启动服务..."
echo

go run main.go

if [ $? -ne 0 ]; then
    echo
    echo "========================================"
    echo "服务启动失败!"
    echo "========================================"
    echo
    exit 1
else
    echo
    echo "========================================"
    echo "服务已停止"
    echo "========================================"
    echo
fi

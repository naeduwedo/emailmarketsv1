@echo off
REM 启动AideCMS后端服务

echo ========================================
echo 启动AideCMS后端服务
echo ========================================
echo.

REM 检查go.mod是否存在
if not exist go.mod (
    echo 错误: 未找到go.mod文件
    echo 请确保在backend目录中运行此脚本
    pause
    exit /b 1
)

echo 检查环境变量...
if not defined CSS_ENABLED (
    echo [警告] CSS_ENABLED未设置,将使用默认值
    set CSS_ENABLED=false
)

echo.
echo 环境变量:
echo CSS_ENABLED=%CSS_ENABLED%
echo.

echo 启动服务...
echo.

go run main.go

if errorlevel 1 (
    echo.
    echo ========================================
    echo 服务启动失败!
    echo ========================================
    echo.
    pause
) else (
    echo.
    echo ========================================
    echo 服务已停止
    echo ========================================
    echo.
)

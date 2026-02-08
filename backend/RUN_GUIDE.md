# 🚀 启动后端服务指南

## 方式1: Windows (推荐)

### 方法A: 使用启动脚本
```cmd
cd backend
start.bat
```

### 方法B: 直接运行
```cmd
cd e:\clarkzhu2020-project\aidecms\backend
go run main.go
```

### 方法C: 启用客服系统后运行
```cmd
cd e:\clarkzhu2020-project\aidecms\backend
set CSS_ENABLED=true
go run main.go
```

---

## 方式2: Linux/Mac

### 方法A: 使用启动脚本
```bash
cd backend
chmod +x start.sh
./start.sh
```

### 方法B: 直接运行
```bash
cd backend
go run main.go
```

### 方法C: 启用客服系统后运行
```bash
cd backend
CSS_ENABLED=true go run main.go
```

---

## 环境变量

### 客服系统配置
```bash
# Windows
set CSS_ENABLED=true

# Linux/Mac
export CSS_ENABLED=true
```

### 或者在 .env 文件中配置
```bash
# 编辑 backend/.env
CSS_ENABLED=true
```

---

## Go工作空间问题

如果遇到 `go.mod file not found` 错误:

### 解决方案1: 关闭工作空间
```bash
cd backend
# 删除或重命名 go.work
del go.work    # Windows
rm go.work     # Linux/Mac
```

### 解决方案2: 使用go run完整路径
```bash
# 在backend目录中运行
cd e:/clarkzhu2020-project/aidecms/backend
go run main.go
```

### 解决方案3: 编译后运行
```bash
cd backend
go build -o aidecms.exe main.go
./aidecms.exe      # Linux/Mac: ./aidecms
```

---

## 预期输出

### 启动成功
```
========================================
启动AideCMS后端服务
========================================

检查环境变量...
CSS_ENABLED=true

启动服务...

[2025-02-07 16:00:00] [INFO] Server starting on :8888
[2025-02-07 16:00:00] [INFO] CSS system initialized
[2025-02-07 16:00:00] [INFO] WebSocket manager started
[2025-02-07 16:00:01] [INFO] Server started successfully
```

### 服务地址
- HTTP: http://localhost:8888
- WebSocket: ws://localhost:8888/api/css/ws

---

## 测试服务

### 1. 检查服务状态
```bash
curl http://localhost:8888/api/css/status
```

### 2. 测试客服API
```bash
curl -X POST http://localhost:8888/api/css/question \
  -H "Content-Type: application/json" \
  -d '{"session_id":"test-001","question":"如何使用产品A？"}'
```

### 3. 测试WebSocket
```javascript
const ws = new WebSocket('ws://localhost:8888/api/css/ws?session_id=test-001');
ws.onmessage = (event) => console.log(JSON.parse(event.data));
```

---

## 常见问题

### 问题1: 端口被占用
```
错误: bind: address already in use
```
**解决**: 修改端口或关闭占用8888端口的程序

### 问题2: 数据库连接失败
```
错误: failed to connect to database
```
**解决**: 检查 .env 中的数据库配置

### 问题3: go.mod not found
**解决**: 确保在backend目录中运行命令

---

## 停止服务

按 `Ctrl+C` 停止服务

---

## 日志

日志文件位置: `backend/logs/app.log`

查看实时日志:
```bash
tail -f backend/logs/app.log    # Linux/Mac
Get-Content backend/logs\app.log -Wait    # Windows PowerShell
```

---

## 开发模式

### 启用热重载
```bash
# 安装air
go install github.com/cosmtrek/air@latest

# 使用air运行
cd backend
air
```

---

## 📚 相关文档

| 文档 | 说明 |
|------|------|
| `QUICK_START.md` | 快速开始 |
| `TEST_NOW.md` | 立即测试 |
| `COMPILE_FIXES.md` | 编译修复 |
| `web/src/CSS_INTEGRATION_STATUS.md` | 前端集成状态 |

---

## 🎯 下一步

1. ✅ 启动后端服务
2. 启动前端服务
3. 测试客服系统
4. 查看文档了解更多功能

**祝使用愉快!** 🚀

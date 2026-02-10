<template>
  <div class="docs-page">
    <section class="page-hero">
      <div class="container">
        <h1 data-aos="fade-up">开发文档</h1>
        <p data-aos="fade-up" data-aos-delay="100">
          快速开始使用 AideCMS
        </p>
      </div>
    </section>

    <section class="docs-content">
      <div class="container">
        <div class="docs-layout">
          <aside class="docs-sidebar" data-aos="fade-right">
            <nav class="docs-nav">
              <div class="nav-section" v-for="section in docsSections" :key="section.title">
                <h3>{{ section.title }}</h3>
                <ul>
                  <li v-for="item in section.items" :key="item.id">
                    <a href="#" :class="{ active: item.id === activeDocId }" @click.prevent="scrollToDoc(item.id)">
                      {{ item.title }}
                    </a>
                  </li>
                </ul>
              </div>
            </nav>
          </aside>

          <main class="docs-main" data-aos="fade-left">
            <div class="doc-content">
              
              <!-- 快速开始 -->
              <div id="quick-start" class="doc-section">
                <h2>快速开始</h2>
                <h3>安装</h3>
                <p>使用 Go modules 安装 AideCMS：</p>
                <div class="code-block">
                  <pre><code>go get github.com/clarkzhu2020/aidecms</code></pre>
                </div>

                <h3>创建项目</h3>
                <p>创建一个新的 Go 项目并初始化：</p>
                <div class="code-block">
                  <pre><code>mkdir myproject && cd myproject
go mod init myproject
go get github.com/clarkzhu2020/aidecms</code></pre>
                </div>

                <h3>基础示例</h3>
                <p>创建 <code>main.go</code> 文件：</p>
                <div class="code-block">
                  <pre><code>package main

import (
    "context"
    "github.com/clarkzhu2020/aidecms/pkg/framework"
)

func main() {
    // 创建应用实例
    app := framework.NewApplication()
    
    // 启动应用（自动初始化所有组件）
    app.Boot()
    
    // 定义路由
    app.RegisterRoutes(func(router *framework.Router) {
        router.GET("/", func(ctx context.Context, c *framework.RequestContext) {
            c.JSON(200, map[string]interface{}{
                "message": "Hello AideCMS!",
            })
        })
    })
    
    // 运行应用
    app.Run()
}</code></pre>
                </div>
              </div>

              <!-- AI 集成 -->
              <div id="ai-integration" class="doc-section">
                <h2>AI 智能集成</h2>
                <p>AideCMS 集成了 CloudWeGo Eino 框架，提供统一的 AI 接口，支持多种主流大模型。</p>
                
                <h3>核心特性</h3>
                <ul>
                  <li>支持 OpenAI, Anthropic, 豆包, 通义千问等多种模型</li>
                  <li>统一的 AI 客户端接口</li>
                  <li>支持流式响应 (SSE)</li>
                  <li>对话上下文管理</li>
                </ul>

                <h3>使用示例</h3>
                <div class="code-block">
                  <pre><code>import "github.com/clarkzhu2020/aidecms/pkg/ai"

// 创建 AI 客户端
config := &ai.Config{
    Provider: "openai",
    APIKey:   "sk-your-key",
    Model:    "gpt-4",
}
client, _ := ai.NewClient(config)

// 简单对话
response, _ := client.CreateCompletion(ctx, "Hello, AI!")
fmt.Println(response)

// 流式对话
stream, _ := client.ChatStream(ctx, "写一首诗")
for chunk := range stream {
    fmt.Print(chunk)
}</code></pre>
                </div>
              </div>

              <!-- Web3 集成 -->
              <div id="web3-integration" class="doc-section">
                <h2>Web3 区块链集成</h2>
                <p>支持 Bitcoin, Ethereum, BSC 和 Solana 四大主流区块链网络。</p>

                <h3>功能支持</h3>
                <ul>
                  <li>多链地址余额查询</li>
                  <li>交易信息查询</li>
                  <li>区块高度查询</li>
                  <li>智能合约交互 (Ethereum/BSC)</li>
                </ul>

                <h3>使用示例</h3>
                <div class="code-block">
                  <pre><code>import "github.com/clarkzhu2020/aidecms/pkg/web3"

manager := web3.GetManager()

// 查询 Ethereum 余额
balance, _ := manager.GetBalance(ctx, web3.Ethereum, "0xd8dA6...")

// 查询 Bitcoin 交易
tx, _ := manager.GetTransaction(ctx, web3.Bitcoin, "tx_hash...")

// 多链查询
addresses := web3.MultiChainAddress{
    Bitcoin:  "1A1zP...",
    Ethereum: "0xd8dA6...",
}
balances, _ := addresses.GetAllBalances(ctx)</code></pre>
                </div>
              </div>

              <!-- 交易所集成 -->
              <div id="exchange-integration" class="doc-section">
                <h2>交易所集成</h2>
                <p>内置 Coinbase, KuCoin, Hyperliquid 等主流交易所 API 对接。</p>

                <h3>功能支持</h3>
                <ul>
                  <li>账户余额查询</li>
                  <li>实时行情获取</li>
                  <li>多交易所价格比较</li>
                  <li>自动化交易支持</li>
                </ul>

                <h3>使用示例</h3>
                <div class="code-block">
                  <pre><code>import "github.com/clarkzhu2020/aidecms/pkg/web3"

manager := web3.GetExchangeManager()

// 查询 Coinbase BTC 余额
balance, _ := manager.GetBalance(ctx, web3.ExchangeCoinbase, "BTC")

// 查询价格
price, _ := manager.GetPrice(ctx, web3.ExchangeCoinbase, "BTC-USD")

// 比较全网价格
prices, _ := web3.GetAllExchangePrices(ctx, "BTC-USD")
for exchange, price := range prices {
    fmt.Printf("%s: $%s\n", exchange, price)
}</code></pre>
                </div>
              </div>

              <!-- 任务调度 -->
              <div id="task-schedule" class="doc-section">
                <h2>任务调度</h2>
                <p>强大的 Cron 调度系统，支持 Cron 表达式和链式调用。</p>

                <h3>使用示例</h3>
                <div class="code-block">
                  <pre><code>import "github.com/clarkzhu2020/aidecms/pkg/schedule"

scheduler := schedule.NewScheduler()

// 每分钟执行
scheduler.NewTask("cleanup").EveryMinute().Do(func() error {
    return cleanup()
})

// 每天凌晨 2:00 执行
scheduler.NewTask("backup").DailyAt(2, 0).Do(func() error {
    return backupDB()
})

// Cron 表达式
scheduler.NewTask("custom").Cron("0 */2 * * *").Do(func() error {
    return customJob()
})</code></pre>
                </div>
              </div>

              <!-- 队列系统 -->
              <div id="queue-system" class="doc-section">
                <h2>队列系统</h2>
                <p>支持 Redis 和内存驱动的消息队列，处理异步任务。</p>

                <h3>使用示例</h3>
                <div class="code-block">
                  <pre><code>import "github.com/clarkzhu2020/aidecms/pkg/queue"

q := queue.NewQueue("redis")

// 推送任务
q.Push(&queue.Job{
    Name: "send-email",
    Data: map[string]interface{}{
        "to": "user@example.com",
        "subject": "Welcome",
    },
    Priority: 1, // 高优先级
})

// 处理任务
q.Process("send-email", func(job *queue.Job) error {
    // 发送邮件逻辑
    return nil
})</code></pre>
                </div>
              </div>

              <!-- 队列系统 -->
              <div id="event-system" class="doc-section">
                <h2>事件系统</h2>
                <p>强大的事件驱动架构,支持同步/异步事件监听。</p>

                <h3>核心特性</h3>
                <ul>
                  <li>同步监听器 - 阻塞执行</li>
                  <li>异步监听器 - Worker Pool 并发</li>
                  <li>优先级支持 - 1-10 级别</li>
                  <li>预定义事件 - 8 种常用事件</li>
                  <li>自定义事件 - 灵活扩展</li>
                </ul>

                <h3>使用示例</h3>
                <div class="code-block">
                  <pre><code>import "github.com/clarkzhu2020/aidecms/pkg/event"

// 获取全局调度器
dispatcher := event.GetGlobalDispatcher()

// 定义事件
type UserCreatedEvent struct {
    UserID    uint
    Email     string
    CreatedAt time.Time
}

// 监听事件
dispatcher.Listen("user.created", func(evt interface{}) {
    userEvt := evt.(*UserCreatedEvent)
    fmt.Printf("用户创建: %s\n", userEvt.Email)
}, event.WithPriority(5))

// 触发事件
dispatcher.Dispatch("user.created", &UserCreatedEvent{
    UserID: 123,
    Email:  "user@example.com",
})</code></pre>
                </div>
              </div>

              <!-- 限流系统 -->
              <div id="rate-limit" class="doc-section">
                <h2>限流系统</h2>
                <p>支持多种算法的限流系统,保护 API 免受滥用。</p>

                <h3>支持的算法</h3>
                <ul>
                  <li><strong>Token Bucket (令牌桶)</strong> - 适合平滑限流</li>
                  <li><strong>Sliding Window (滑动窗口)</strong> - 精确的速率控制</li>
                  <li><strong>Fixed Window (固定窗口)</strong> - 简单高效</li>
                </ul>

                <h3>使用示例</h3>
                <div class="code-block">
                  <pre><code>import "github.com/clarkzhu2020/aidecms/pkg/ratelimit"

// 创建令牌桶限流器 (100请求/秒)
limiter := ratelimit.NewTokenBucket(100, time.Second)

// Hertz 中间件
func RateLimitMiddleware() app.HandlerFunc {
    limiter := ratelimit.NewTokenBucket(100, time.Second)
    return func(ctx context.Context, c *app.RequestContext) {
        if !limiter.Allow(c.GetString("client_ip")) {
            c.JSON(429, map[string]string{"error": "Too Many Requests"})
            c.Abort()
            return
        }
        c.Next(ctx)
    }
}</code></pre>
                </div>

                <h3>中间件使用</h3>
                <div class="code-block">
                  <pre><code>// 全局限流
api.Use(ratelimit.GlobalMiddleware(1000, time.Minute))

// IP 限流
api.Use(ratelimit.IPMiddleware(10, time.Second))

// 用户限流
api.Use(ratelimit.UserMiddleware(100, time.Hour))</code></pre>
                </div>
              </div>

              <!-- 健康检查 -->
              <div id="health-check" class="doc-section">
                <h2>健康检查</h2>
                <p>完整的健康检查系统,支持 Kubernetes 集成。</p>

                <h3>内置检查器</h3>
                <ul>
                  <li>Database Checker - 数据库连接检查</li>
                  <li>Redis Checker - Redis 连接检查</li>
                  <li>Memory Checker - 内存使用监控</li>
                  <li>Disk Checker - 磁盘空间监控</li>
                  <li>HTTP Checker - 外部服务检查</li>
                </ul>

                <h3>使用示例</h3>
                <div class="code-block">
                  <pre><code>import "github.com/clarkzhu2020/aidecms/pkg/health"

// 创建健康检查器
checker := health.NewChecker()

// 添加检查项
checker.AddCheck("database", &health.DatabaseCheck{
    DB: db.DB,
})

checker.AddCheck("redis", &health.RedisCheck{
    Client: redis.Client,
})

checker.AddCheck("memory", &health.MemoryCheck{
    Threshold: 90 * 1024 * 1024 * 1024, // 90GB
})

// 执行检查
result := checker.Check(context.Background())
if result.IsHealthy() {
    fmt.Println("系统健康")
} else {
    fmt.Printf("系统异常: %v\n", result.Unhealthy())
}</code></pre>
                </div>

                <h3>HTTP 端点</h3>
                <div class="code-block">
                  <pre><code>// /health - 基本健康检查
// /health/ready - Readiness Probe
// /health/live - Liveness Probe
// /health/detailed - 详细检查结果

r.GET("/health", func(ctx context.Context, c *app.RequestContext) {
    result := checker.Check(ctx)
    status := 200
    if !result.IsHealthy() {
        status = 503
    }
    c.JSON(status, result)
})</code></pre>
                </div>
              </div>

              <!-- API 参考 -->
              <div id="api-reference" class="doc-section">
                <h2>API 开发</h2>
                <p>基于 Hertz 框架的强大 API 开发支持。</p>

                <h3>路由定义</h3>
                <div class="code-block">
                  <pre><code>import "github.com/cloudwego/hertz/pkg/app/server"

func RegisterAPIRoutes(h *server.Hertz) {
    api := h.Group("/api")
    {
        api.GET("/users", userController.Index)
        api.POST("/users", userController.Store)
        api.GET("/users/:id", userController.Show)
        api.PUT("/users/:id", userController.Update)
        api.DELETE("/users/:id", userController.Delete)
    }
}</code></pre>
                </div>

                <h3>请求验证</h3>
                <div class="code-block">
                  <pre><code>type CreateUserRequest struct {
    Name     string `json:"name" validate:"required,min=3"`
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required,min=8"`
}

func (c *UserController) Store(ctx context.Context, hCtx *app.RequestContext) {
    var req CreateUserRequest
    if err := hCtx.BindAndValidate(&req); err != nil {
        hCtx.JSON(400, map[string]string{"error": err.Error()})
        return
    }
    // 处理请求...
}</code></pre>
                </div>

                <h3>中间件</h3>
                <div class="code-block">
                  <pre><code>// 认证中间件
func AuthMiddleware() app.HandlerFunc {
    return func(ctx context.Context, hCtx *app.RequestContext) {
        token := hCtx.GetHeader("Authorization")
        if token == "" {
            hCtx.AbortWithStatusJSON(401, map[string]string{
                "error": "Unauthorized",
            })
            return
        }
        // 验证 token...
        hCtx.Next(ctx)
    }
}

// CORS 中间件
func CORSMiddleware() app.HandlerFunc {
    return func(ctx context.Context, hCtx *app.RequestContext) {
        hCtx.Header("Access-Control-Allow-Origin", "*")
        hCtx.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE")
        hCtx.Header("Access-Control-Allow-Headers", "Content-Type,Authorization")
        if hCtx.Request.Method() == "OPTIONS" {
            hCtx.AbortWithStatus(204)
            return
        }
        hCtx.Next(ctx)
    }
}</code></pre>
                </div>
              </div>

              <!-- 智能客服 API -->
              <div id="css-api" class="doc-section">
                <h2>智能客服 API</h2>
                <p>基于 AI 的智能客服系统,支持 RAG 检索和多轮对话。</p>

                <h3>核心功能</h3>
                <ul>
                  <li>RAG 检索增强生成</li>
                  <li>多轮对话上下文管理</li>
                  <li>置信度评估</li>
                  <li>智能转人工</li>
                  <li>WebSocket 实时通讯</li>
                </ul>

                <h3>API 端点</h3>
                <div class="code-block">
                  <pre><code>// WebSocket 连接
GET /api/css/ws?session_id={id}&channel=web

// 发送问题
POST /api/css/question
{
    "session_id": "uuid",
    "question": "如何使用产品A？",
    "channel": "web"
}

// 获取对话历史
GET /api/css/history/{session_id}

// 关闭会话
POST /api/css/session/{session_id}/close

// 获取系统状态
GET /api/css/status</code></pre>
                </div>

                <h3>响应格式</h3>
                <div class="code-block">
                  <pre><code>{
    "success": true,
    "data": {
        "session_id": "uuid",
        "answer": "产品A的使用方法如下...",
        "confidence": 0.85,
        "sources": [{
            "document_id": "doc-001",
            "title": "产品A使用指南",
            "relevance": 0.92,
            "snippet": "产品A是一款智能办公软件..."
        }],
        "actions": ["查看详细文档", "联系技术支持"],
        "duration": 1250,
        "timestamp": 1707331200
    }
}</code></pre>
                </div>

                <h3>配置项</h3>
                <div class="code-block">
                  <pre><code>CSS_ENABLED=true                          # 启用客服系统
CSS_DEFAULT_MODEL=qianwen                 # 默认AI模型
CSS_TEMPERATURE=0.7                        # 温度参数
CSS_MAX_TOKENS=1000                        # 最大Token数
CSS_TOP_K=5                                # RAG检索Top-K
CSS_CONFIDENCE_THRESHOLD=0.6               # 置信度阈值
CSS_TRANSFER_ON_LOW_CONFIDENCE=true        # 低置信度时转接
CSS_TRANSFER_KEYWORDS=投诉,退款,人工,转接   # 转接关键词
CSS_SESSION_TIMEOUT=1800                   # 会话超时(秒)</code></pre>
                </div>
              </div>

              <!-- 数据库 -->
              <div id="database" class="doc-section">
                <h2>数据库</h2>
                <p>支持 MySQL、PostgreSQL、SQLite 多种数据库。</p>

                <h3>模型定义</h3>
                <div class="code-block">
                  <pre><code>package models

import "gorm.io/gorm"
import "time"

type User struct {
    ID        uint           `gorm:"primaryKey" json:"id"`
    Name      string         `gorm:"size:100;not null" json:"name"`
    Email     string         `gorm:"size:100;uniqueIndex" json:"email"`
    Password  string         `gorm:"size:255;not null" json:"-"`
    Status    string         `gorm:"size:20;default:active" json:"status"`
    CreatedAt time.Time      `json:"created_at"`
    UpdatedAt time.Time      `json:"updated_at"`
    DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// 自动迁移
func AutoMigrate(db *gorm.DB) {
    db.AutoMigrate(&User{})
}</code></pre>
                </div>

                <h3>查询操作</h3>
                <div class="code-block">
                  <pre><code>// 查询所有
var users []User
db.Find(&users)

// 条件查询
db.Where("name = ?", "John").First(&user)

// 分页查询
db.Offset((page - 1) * pageSize).Limit(pageSize).Find(&users)

// 关联查询
db.Preload("Posts").First(&user)

// 事务
db.Transaction(func(tx *gorm.DB) error {
    if err := tx.Create(&user).Error; err != nil {
        return err
    }
    return tx.Create(&profile).Error
})</code></pre>
                </div>
              </div>

              <!-- 邮件系统 -->
              <div id="mail-system" class="doc-section">
                <h2>邮件系统</h2>
                <p>支持 SMTP、模板邮件、批量发送和异步队列。</p>

                <h3>发送简单邮件</h3>
                <div class="code-block">
                  <pre><code>import "github.com/clarkzhu2020/aidecms/pkg/mail"

// 发送邮件
err := mail.Send(mail.Email{
    To:      "user@example.com",
    Subject: "欢迎注册",
    Body:    "感谢您注册我们的服务！",
})</code></pre>
                </div>

                <h3>模板邮件</h3>
                <div class="code-block" v-pre>
                  <pre><code>// 定义模板
const welcomeTemplate = `<!DOCTYPE html>
<html>
<body>
    <h1>欢迎, {{.Name}}!</h1>
    <p>感谢您注册 {{.AppName}}。</p>
</body>
</html>`

// 发送模板邮件
err := mail.SendTemplate(mail.Email{
    To:       "user@example.com",
    Subject:  "欢迎注册",
    Template: welcomeTemplate,
    Data: map[string]interface{}{
        "Name":    "John",
        "AppName": "AideCMS",
    },
})</code></pre>
                </div>

                <h3>配置项</h3>
                <div class="code-block">
                  <pre><code>MAIL_HOST=smtp.gmail.com
MAIL_PORT=587
MAIL_USERNAME=your@email.com
MAIL_PASSWORD=your-password
MAIL_ENCRYPTION=tls
MAIL_FROM_ADDRESS=noreply@example.com
MAIL_FROM_NAME=AideCMS</code></pre>
                </div>
              </div>

              <!-- 存储系统 -->
              <div id="storage-system" class="doc-section">
                <h2>存储系统</h2>
                <p>支持本地存储、云存储(OSS/S3)、文件上传和管理。</p>

                <h3>文件上传</h3>
                <div class="code-block">
                  <pre><code>import "github.com/clarkzhu2020/aidecms/pkg/storage"

// 上传文件
file, err := c.FormFile("file")
if err != nil {
    return err
}

// 保存文件
url, err := storage.Upload(file, "uploads/")
if err != nil {
    return err
}

// 返回文件 URL
c.JSON(200, map[string]string{
    "url": url,
})</code></pre>
                </div>

                <h3>文件管理</h3>
                <div class="code-block">
                  <pre><code>// 删除文件
err := storage.Delete("uploads/image.jpg")

// 获取文件信息
info, err := storage.Info("uploads/image.jpg")

// 列出目录
files, err := storage.List("uploads/")</code></pre>
                </div>

                <h3>配置项</h3>
                <div class="code-block">
                  <pre><code>STORAGE_DRIVER=local
STORAGE_ROOT=./storage
STORAGE_URL_PREFIX=/storage

# 云存储配置
STORAGE_DRIVER=s3
STORAGE_S3_BUCKET=my-bucket
STORAGE_S3_REGION=us-east-1
STORAGE_S3_ACCESS_KEY=xxx
STORAGE_S3_SECRET_KEY=xxx</code></pre>
                </div>
              </div>

              <!-- 会话管理 -->
              <div id="session-system" class="doc-section">
                <h2>会话管理</h2>
                <p>支持 Redis 和内存存储的会话管理系统。</p>

                <h3>会话中间件</h3>
                <div class="code-block">
                  <pre><code>import "github.com/clarkzhu2020/aidecms/pkg/session"

// 使用会话中间件
r.Use(session.Middleware())

// 在控制器中使用
func (c *UserController) Login(ctx context.Context, hCtx *app.RequestContext) {
    sess := session.FromContext(hCtx)
    sess.Set("user_id", 123)
    sess.Set("role", "admin")
    sess.Save()
}</code></pre>
                </div>

                <h3>会话操作</h3>
                <div class="code-block">
                  <pre><code>// 获取会话
sess := session.FromContext(hCtx)

// 设置值
sess.Set("key", "value")

// 获取值
value := sess.Get("key")

// 删除值
sess.Delete("key")

// 清空会话
sess.Clear()

// 销毁会话
sess.Destroy()}</code></pre>
                </div>

                <h3>配置项</h3>
                <div class="code-block">
                  <pre><code>SESSION_DRIVER=redis
SESSION_LIFETIME=7200        # 会话有效期(秒)
SESSION_PREFIX=session_
SESSION_COOKIE_NAME=sess_id
SESSION_SECURE=true           # HTTPS only
SESSION_HTTPONLY=true</code></pre>
                </div>
              </div>

              <!-- 多邮件服务器 -->
              <div id="multi-mail" class="doc-section">
                <h2>多邮件服务器</h2>
                <p>支持多邮件服务器配置，提供自动故障切换、负载均衡和健康检查功能。</p>

                <h3>核心特性</h3>
                <ul>
                  <li>自动故障切换 - 当服务器不可用时自动切换</li>
                  <li>负载均衡 - 支持轮询、优先级、权重模式</li>
                  <li>健康检查 - 实时监控服务器状态</li>
                  <li>智能封禁检测 - 自动识别限流和封禁</li>
                  <li>批量发送优化 - 群发自动分配到多服务器</li>
                </ul>

                <h3>配置示例</h3>
                <div class="code-block">
                  <pre><code># 多服务器配置
MAIL_FAILOVER_ENABLED=true
MAIL_LOAD_BALANCE_MODE=round_robin  # round_robin, priority, weighted
MAIL_HEALTH_CHECK_INTERVAL=60

# 多服务器JSON配置
MAIL_SERVERS=[
  {
    "id": "gmail_primary",
    "host": "smtp.gmail.com",
    "port": 587,
    "username": "user@gmail.com",
    "password": "password",
    "encryption": "tls",
    "from_name": "Your Company",
    "from_email": "user@gmail.com",
    "enabled": true,
    "priority": 1,
    "weight": 10
  },
  {
    "id": "outlook_secondary",
    "host": "smtp-mail.outlook.com",
    "port": 587,
    "username": "user@outlook.com",
    "password": "password",
    "encryption": "tls",
    "from_name": "Your Company",
    "from_email": "user@outlook.com",
    "enabled": true,
    "priority": 2,
    "weight": 8
  }
]</code></pre>
                </div>

                <h3>API 端点</h3>
                <div class="code-block">
                  <pre><code>// 发送邮件
POST /api/multi-mail/send

// 批量发送
POST /api/multi-mail/send-bulk

// 获取服务器状态
GET /api/multi-mail/servers

// 检查服务器健康
GET /api/multi-mail/server/health?server_id=gmail_primary

// 封禁/解封服务器
POST /api/multi-mail/server/ban
POST /api/multi-mail/server/unban

// 测试所有服务器
GET /api/multi-mail/test</code></pre>
                </div>

                <h3>使用示例</h3>
                <div class="code-block">
                  <pre><code>// 发送单封邮件
curl -X POST http://localhost:8888/api/multi-mail/send \
  -H "Content-Type: application/json" \
  -d '{
    "to": ["user@example.com"],
    "subject": "测试邮件",
    "body": "这是一封测试邮件"
  }'

// 批量发送
curl -X POST http://localhost:8888/api/multi-mail/send-bulk \
  -H "Content-Type: application/json" \
  -d '{
    "emails": [
      {"to": ["user1@example.com"], "subject": "主题1", "body": "内容1"},
      {"to": ["user2@example.com"], "subject": "主题2", "body": "内容2"}
    ]
  }'</code></pre>
                </div>
              </div>

              <!-- 支付网关 -->
              <div id="payment-gateways" class="doc-section">
                <h2>支付网关集成</h2>
                <p>集成多种主流支付网关，包括 Stripe、PayPal、MoonPay、Coinbase Commerce 等。</p>

                <h3>支持的支付网关</h3>
                <ul>
                  <li><strong>Stripe</strong> - 全球领先的在线支付处理平台</li>
                  <li><strong>PayPal</strong> - 最受欢迎的在线支付解决方案</li>
                  <li><strong>MoonPay</strong> - 加密货币购买服务</li>
                  <li><strong>Coinbase Commerce</strong> - 加密货币支付和交易</li>
                </ul>

                <h3>Stripe 集成</h3>
                <div class="code-block">
                  <pre><code># Stripe 配置
STRIPE_ENABLED=true
STRIPE_SECRET_KEY=sk_test_your_secret_key
STRIPE_PUBLISHABLE_KEY=pk_test_your_publishable_key
STRIPE_WEBHOOK_SECRET=whsec_your_webhook_secret</code></pre>
                </div>

                <h3>Stripe API</h3>
                <div class="code-block">
                  <pre><code>// 创建支付意图
POST /api/stripe/payments/intent

// 确认支付
POST /api/stripe/payments/{paymentIntentID}/confirm

// 退款
POST /api/stripe/payments/{id}/refund

// Webhook 处理
POST /api/stripe/webhook</code></pre>
                </div>

                <h3>PayPal 集成</h3>
                <div class="code-block">
                  <pre><code># PayPal 配置
PAYPAL_ENABLED=true
PAYPAL_CLIENT_ID=your_client_id
PAYPAL_CLIENT_SECRET=your_client_secret
PAYPAL_MODE=sandbox  # sandbox 或 live</code></pre>
                </div>

                <h3>PayPal API</h3>
                <div class="code-block">
                  <pre><code>// 创建支付订单
POST /api/payments

// 获取支付详情
GET /api/payments/{id}

// 捕获支付
POST /api/payments/capture/{paypal_order_id}

// 退款
POST /api/payments/{payment_id}/refund</code></pre>
                </div>

                <h3>MoonPay 集成（加密货币）</h3>
                <div class="code-block">
                  <pre><code># MoonPay 配置
MOONPAY_ENABLED=true
MOONPAY_API_KEY=your_api_key
MOONPAY_SECRET_KEY=your_secret_key
MOONPAY_SANDBOX=true</code></pre>
                </div>

                <h3>MoonPay API</h3>
                <div class="code-block">
                  <pre><code>// 创建交易
POST /api/moonpay/transactions

// 获取交易详情
GET /api/moonpay/transactions/:id

// 获取报价
POST /api/moonpay/quote

// 生成 Widget URL
POST /api/moonpay/widget-url</code></pre>
                </div>

                <h3>Coinbase Commerce 集成</h3>
                <div class="code-block">
                  <pre><code># Coinbase 配置
COINBASE_ENABLED=true
COINBASE_API_KEY=your_api_key
COINBASE_API_SECRET=your_api_secret
COINBASE_ACCOUNT_ID=your_account_id
COINBASE_SANDBOX=true</code></pre>
                </div>

                <h3>Coinbase API</h3>
                <div class="code-block">
                  <pre><code>// Payment Link API
POST /api/coinbase/payment-links
GET /api/coinbase/payment-links/:id

// Trade API
POST /api/coinbase/orders
GET /api/coinbase/orders/:id
GET /api/coinbase/products
GET /api/coinbase/products/:productId/ticker</code></pre>
                </div>

                <h3>使用示例</h3>
                <div class="code-block">
                  <pre><code>// 创建 Stripe 支付意图
curl -X POST http://localhost:8888/api/stripe/payments/intent \
  -H "Content-Type: application/json" \
  -d '{
    "order_id": "ORDER-123456",
    "amount": 1000,
    "currency": "usd",
    "description": "商品描述"
  }'

// 创建 PayPal 支付订单
curl -X POST http://localhost:8888/api/payments \
  -H "Content-Type: application/json" \
  -d '{
    "order_id": "ORDER-123456",
    "amount": 99.99,
    "currency": "USD",
    "description": "商品描述"
  }'

// 创建 MoonPay 加密货币购买
curl -X POST http://localhost:8888/api/moonpay/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "baseCurrencyAmount": 100.00,
    "baseCurrencyCode": "USD",
    "currencyCode": "BTC",
    "walletAddress": "0x..."
  }'</code></pre>
                </div>
              </div>

              <!-- KuCoin 交易所 -->
              <div id="kucoin" class="doc-section">
                <h2>KuCoin 交易所集成</h2>
                <p>完整的 KuCoin 交易所功能支持，包括订单管理、账户查询和市场数据获取。</p>

                <h3>核心功能</h3>
                <ul>
                  <li>订单管理 - 创建、查询、取消订单</li>
                  <li>账户管理 - 查询余额、同步账户</li>
                  <li>市场数据 - Ticker、订单簿、K线、成交记录</li>
                  <li>余额快照 - 创建历史余额快照</li>
                  <li>HMAC SHA256 签名认证</li>
                  <li>沙盒/生产环境支持</li>
                </ul>

                <h3>配置示例</h3>
                <div class="code-block">
                  <pre><code># KuCoin 配置
KUCOIN_ENABLED=true
KUCOIN_API_KEY=your_api_key
KUCOIN_API_SECRET=your_api_secret
KUCOIN_PASSPHRASE=your_passphrase
KUCOIN_SANDBOX=true</code></pre>
                </div>

                <h3>市场数据 API</h3>
                <div class="code-block">
                  <pre><code>// 获取交易对列表
GET /api/kucoin/symbols?market=BTC

// 获取 Ticker
GET /api/kucoin/ticker?symbol=BTC-USDT

// 获取订单簿
GET /api/kucoin/orderbook?symbol=BTC-USDT

// 获取市场成交记录
GET /api/kucoin/trades?symbol=BTC-USDT

// 获取 K 线数据
GET /api/kucoin/klines?symbol=BTC-USDT&type=1hour

// 获取 24 小时统计
GET /api/kucoin/24h-stats?symbol=BTC-USDT</code></pre>
                </div>

                <h3>账户管理 API</h3>
                <div class="code-block">
                  <pre><code>// 获取账户列表
GET /api/kucoin/accounts?currency=USDT&type=trade

// 获取账户详情
GET /api/kucoin/accounts/:accountId

// 同步账户信息
POST /api/kucoin/accounts/sync

// 创建余额快照
POST /api/kucoin/balance/snapshot</code></pre>
                </div>

                <h3>订单管理 API</h3>
                <div class="code-block">
                  <pre><code>// 创建订单
POST /api/kucoin/orders

// 取消订单
DELETE /api/kucoin/orders/:orderId

// 获取订单详情
GET /api/kucoin/orders/:orderId

// 获取未成交订单
GET /api/kucoin/orders?symbol=BTC-USDT

// 获取已成交订单
GET /api/kucoin/orders/closed?symbol=BTC-USDT</code></pre>
                </div>

                <h3>使用示例</h3>
                <div class="code-block">
                  <pre><code>// 创建限价买单
curl -X POST http://localhost:8888/api/kucoin/orders \
  -H "Content-Type: application/json" \
  -d '{
    "clientOid": "buy-btc-001",
    "symbol": "BTC-USDT",
    "side": "buy",
    "type": "limit",
    "price": "45000.00",
    "size": "0.001",
    "timeInForce": "GTC"
  }'

// 创建市价卖单
curl -X POST http://localhost:8888/api/kucoin/orders \
  -H "Content-Type: application/json" \
  -d '{
    "clientOid": "sell-btc-001",
    "symbol": "BTC-USDT",
    "side": "sell",
    "type": "market",
    "size": "0.001"
  }'

// 获取账户余额
curl http://localhost:8888/api/kucoin/accounts?currency=USDT

// 获取 BTC-USDT 的 Ticker
curl http://localhost:8888/api/kucoin/ticker?symbol=BTC-USDT</code></pre>
                </div>

                <h3>订单类型说明</h3>
                <ul>
                  <li><strong>limit</strong> - 限价单，指定价格</li>
                  <li><strong>market</strong> - 市价单，按当前市场价格成交</li>
                  <li><strong>stop</strong> - 止损单，触发后变为市价单</li>
                </ul>

                <h3>订单有效期 (TimeInForce)</h3>
                <ul>
                  <li><strong>GTC</strong> - Good Till Canceled，取消前有效</li>
                  <li><strong>IOC</strong> - Immediate or Cancel，立即成交或取消</li>
                  <li><strong>FOK</strong> - Fill or Kill，全部成交或取消</li>
                </ul>
              </div>

            </div>
          </main>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

// 开发文档页面 - 始终保持中文内容

const activeDocId = ref('quick-start')

const docsSections = [
  {
    title: '快速开始',
    items: [
      { title: '快速开始', id: 'quick-start' }
    ]
  },
  {
    title: '核心功能',
    items: [
      { title: 'AI 智能集成', id: 'ai-integration' },
      { title: 'Web3 集成', id: 'web3-integration' },
      { title: '交易所集成', id: 'exchange-integration' }
    ]
  },
  {
    title: '系统组件',
    items: [
      { title: '任务调度', id: 'task-schedule' },
      { title: '队列系统', id: 'queue-system' },
      { title: '事件系统', id: 'event-system' },
      { title: '限流系统', id: 'rate-limit' },
      { title: '健康检查', id: 'health-check' }
    ]
  },
  {
    title: 'API 参考',
    items: [
      { title: 'API 开发', id: 'api-reference' },
      { title: '智能客服 API', id: 'css-api' }
    ]
  },
  {
    title: '其他功能',
    items: [
      { title: '数据库', id: 'database' },
      { title: '邮件系统', id: 'mail-system' },
      { title: '多邮件服务器', id: 'multi-mail' },
      { title: '支付网关', id: 'payment-gateways' },
      { title: 'KuCoin 交易所', id: 'kucoin' },
      { title: '存储系统', id: 'storage-system' },
      { title: '会话管理', id: 'session-system' }
    ]
  }
]

const scrollToDoc = (id: string) => {
  activeDocId.value = id
  const element = document.getElementById(id)
  if (element) {
    element.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }
}
</script>

<style scoped>
.page-hero {
  padding: 140px 0 80px;
  background: var(--gradient-primary);
  color: white;
  text-align: center;
}

.page-hero h1 {
  font-size: 3rem;
  font-weight: 800;
  margin-bottom: 1rem;
}

.page-hero p {
  font-size: 1.25rem;
  opacity: 0.9;
}

.docs-content {
  padding: 80px 0;
  background: var(--bg-secondary);
}

.docs-layout {
  display: grid;
  grid-template-columns: 280px 1fr;
  gap: 4rem;
  align-items: start;
}

.docs-sidebar {
  position: sticky;
  top: 100px;
  background: var(--bg-color);
  border-radius: 16px;
  padding: 2rem;
  box-shadow: var(--shadow-sm);
  border: 1px solid var(--border-color);
}

.nav-section {
  margin-bottom: 2rem;
}

.nav-section:last-child {
  margin-bottom: 0;
}

.nav-section h3 {
  font-size: 0.875rem;
  font-weight: 600;
  color: var(--text-tertiary);
  text-transform: uppercase;
  margin-bottom: 1rem;
  letter-spacing: 0.05em;
}

.nav-section ul {
  list-style: none;
}

.nav-section li {
  margin-bottom: 0.5rem;
}

.nav-section a {
  display: block;
  padding: 0.5rem 1rem;
  color: var(--text-secondary);
  text-decoration: none;
  border-radius: 8px;
  transition: all 0.3s ease;
  font-size: 0.95rem;
}

.nav-section a:hover {
  background: var(--bg-secondary);
  color: var(--primary-color);
}

.nav-section a.active {
  background: var(--gradient-primary);
  color: white;
}

.docs-main {
  background: var(--bg-color);
  border-radius: 16px;
  padding: 3rem;
  box-shadow: var(--shadow-sm);
  border: 1px solid var(--border-color);
}

.doc-content h2 {
  font-size: 2rem;
  font-weight: 700;
  color: var(--text-primary);
  margin-bottom: 1.5rem;
  padding-bottom: 1rem;
  border-bottom: 1px solid var(--border-color);
}

.doc-section {
  margin-bottom: 4rem;
  scroll-margin-top: 100px;
}

.doc-section h3 {
  font-size: 1.5rem;
  font-weight: 600;
  color: var(--text-primary);
  margin: 2rem 0 1rem;
}

.doc-section p {
  color: var(--text-secondary);
  line-height: 1.8;
  margin-bottom: 1rem;
}

.doc-section ul {
  margin-bottom: 1.5rem;
  padding-left: 1.5rem;
  color: var(--text-secondary);
}

.doc-section li {
  margin-bottom: 0.5rem;
  line-height: 1.6;
}

.doc-section code {
  background: var(--bg-secondary);
  padding: 2px 6px;
  border-radius: 4px;
  font-family: var(--font-mono);
  font-size: 0.875rem;
  color: var(--primary-color);
}

.code-block {
  background: #1e293b;
  border-radius: 12px;
  padding: 1.5rem;
  margin: 1.5rem 0;
  overflow-x: auto;
  border: 1px solid rgba(255, 255, 255, 0.1);
}

.code-block pre {
  margin: 0;
  color: #e2e8f0;
  font-family: var(--font-mono);
  font-size: 0.875rem;
  line-height: 1.7;
}

@media (max-width: 968px) {
  .docs-layout {
    grid-template-columns: 1fr;
  }

  .docs-sidebar {
    position: static;
    margin-bottom: 2rem;
  }

  .docs-main {
    padding: 2rem;
  }
}
</style>

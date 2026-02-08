package controllers

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/clarkzhu2020/aidecms/pkg/css"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/cloudwego/hertz/pkg/protocol"
	"github.com/gorilla/websocket"
)

// CustomerServiceController 客服系统控制器
type CustomerServiceController struct {
	engine      *css.CSSEngine
	wsManager  *css.WSManager
	aiManager  interface{}
	db         interface{}
}

// NewCustomerServiceController 创建客服控制器
func NewCustomerServiceController() *CustomerServiceController {
	return &CustomerServiceController{}
}

// Init 初始化控制器
func (c *CustomerServiceController) Init(engine *css.CSSEngine, wsManager *css.WSManager) {
	c.engine = engine
	c.wsManager = wsManager
}

// WebSocket WebSocket连接处理
func (c *CustomerServiceController) WebSocket(ctx context.Context, hCtx *app.RequestContext) {
	// WebSocket升级器
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true // 允许所有来源,生产环境需要限制
		},
	}

	// 获取参数
	sessionID := hCtx.Query("session_id")
	channel := hCtx.Query("channel")

	if sessionID == "" {
		sessionID = generateSessionID()
	}
	if channel == "" {
		channel = "web"
	}

	// 升级HTTP连接为WebSocket
	conn, err := upgrader.Upgrade(&httpResponseWriter{hCtx}, httpRequestFromHertz(hCtx), nil)
	if err != nil {
		hlog.Errorf("[CSS] Failed to upgrade to WebSocket: %v", err)
		return
	}
	defer conn.Close()

	// 注册客户端到管理器
	client, err := c.wsManager.Register(ctx, hCtx, conn, sessionID, channel)
	if err != nil {
		hlog.Errorf("[CSS] Failed to register client: %v", err)
		return
	}
	defer c.wsManager.Unregister(client)

	hlog.Infof("[CSS] WebSocket connection established: %s (session: %s, channel: %s)", client.ID, sessionID, channel)

	// 启动客户端处理
	go c.wsManager.SendLoop(client)
	c.wsManager.ReceiveLoop(ctx, client)
}

// SendQuestion 发送问题(REST API)
func (c *CustomerServiceController) SendQuestion(ctx context.Context, hCtx *app.RequestContext) {
	var req struct {
		SessionID string `json:"session_id"`
	Question  string `json:"question" binding:"required"`
		Channel   string `json:"channel"`
	}

	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "Invalid request format",
		})
		return
	}

	// 设置默认session_id
	if req.SessionID == "" {
		req.SessionID = generateSessionID()
	}

	// 设置默认channel
	if req.Channel == "" {
		req.Channel = "web"
	}

	startTime := time.Now()

	// 调用引擎处理
	answer, err := c.engine.ProcessQuestion(ctx, req.SessionID, req.Question)
	if err != nil {
		hlog.CtxErrorf(ctx, "[CSS] Failed to process question: %v", err)
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   "Failed to process question",
		})
		return
	}

	duration := time.Since(startTime).Milliseconds()

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"session_id":  req.SessionID,
			"answer":      answer.Content,
			"confidence":  answer.Confidence,
			"sources":     answer.Sources,
			"actions":     answer.SuggestedActions,
			"duration":    duration,
			"timestamp":   time.Now().Unix(),
		},
	})
}

// GetHistory 获取对话历史
func (c *CustomerServiceController) GetHistory(ctx context.Context, hCtx *app.RequestContext) {
	sessionID := hCtx.Param("session_id")

	if sessionID == "" {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "session_id is required",
		})
		return
	}

	// TODO: 从数据库获取历史
	messages := []map[string]interface{}{}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"data":    messages,
	})
}

// GetStatus 获取系统状态
func (c *CustomerServiceController) GetStatus(ctx context.Context, hCtx *app.RequestContext) {
	stats := c.engine.GetEngineStats()

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"engine":    stats,
			"timestamp": time.Now().Unix(),
		},
	})
}

// CloseSession 关闭会话
func (c *CustomerServiceController) CloseSession(ctx context.Context, hCtx *app.RequestContext) {
	// TODO: 关闭会话逻辑

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"message": "Session closed",
	})
}

// generateSessionID 生成会话ID
func generateSessionID() string {
	return fmt.Sprintf("sess_%d", time.Now().UnixNano())
}

// 配置辅助函数
func getConfig(key, defaultValue string) string {
	return defaultValue
}

func getConfigInt(key string, defaultValue int) int {
	return defaultValue
}

func getConfigFloat(key string, defaultValue float64) float64 {
	return defaultValue
}

func getConfigBool(key string, defaultValue bool) bool {
	return defaultValue
}

func getConfigList(key string, defaultValue []string) []string {
	return defaultValue
}

// httpResponseWriter 适配器，将 Hertz 的 ResponseWriter 适配为 http.ResponseWriter
type httpResponseWriter struct {
	ctx *app.RequestContext
}

func (w *httpResponseWriter) Header() http.Header {
	header := make(http.Header)
	w.ctx.Response.Header.VisitAll(func(key, value []byte) {
		header.Add(string(key), string(value))
	})
	return header
}

func (w *httpResponseWriter) Write(data []byte) (int, error) {
	return w.ctx.Response.BodyWriter().Write(data)
}

func (w *httpResponseWriter) WriteHeader(statusCode int) {
	w.ctx.Response.SetStatusCode(statusCode)
}

// httpRequestFromHertz 从 Hertz RequestContext 创建 http.Request
func httpRequestFromHertz(hCtx *app.RequestContext) *http.Request {
	req := &http.Request{
		Method: string(hCtx.Request.Method()),
		URL:    parseURL(hCtx.Request.URI().RequestURI()),
		Header: convertHertzHeader(&hCtx.Request.Header),
	}
	return req
}

// parseURL 从 RequestURI 解析 URL
func parseURL(requestURI []byte) *url.URL {
	parsedURL, _ := url.Parse(string(requestURI))
	if parsedURL == nil {
		parsedURL = &url.URL{}
	}
	return parsedURL
}

// convertHertzHeader 转换 Hertz 的 Header 为标准 http.Header
func convertHertzHeader(h *protocol.RequestHeader) http.Header {
	header := make(http.Header)
	h.VisitAll(func(key, value []byte) {
		header.Add(string(key), string(value))
	})
	return header
}


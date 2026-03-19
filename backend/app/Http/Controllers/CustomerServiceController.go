package controllers

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/clarkzhu2020/aidecms/pkg/css"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/adaptor"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

type CustomerServiceController struct {
	engine    *css.CSSEngine
	wsManager *css.WSManager
	aiManager interface{}
	db        interface{}
}

func NewCustomerServiceController() *CustomerServiceController {
	return &CustomerServiceController{}
}

func (c *CustomerServiceController) Init(engine *css.CSSEngine, wsManager *css.WSManager) {
	c.engine = engine
	c.wsManager = wsManager
}

func (c *CustomerServiceController) WebSocket(ctx context.Context, hCtx *app.RequestContext) {
	h := adaptor.HertzHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.handleWebSocket(w, r)
	}))
	h(ctx, hCtx)
}

func (c *CustomerServiceController) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		hlog.Errorf("[CSS] Failed to upgrade to WebSocket: %v", err)
		return
	}
	defer conn.Close()

	sessionID := r.URL.Query().Get("session_id")
	channel := r.URL.Query().Get("channel")

	if sessionID == "" {
		sessionID = generateSessionID()
	}
	if channel == "" {
		channel = "web"
	}

	client, err := c.wsManager.Register(context.Background(), nil, conn, sessionID, channel)
	if err != nil {
		hlog.Errorf("[CSS] Failed to register client: %v", err)
		return
	}
	defer c.wsManager.Unregister(client)

	hlog.Infof("[CSS] WebSocket connection established: %s (session: %s, channel: %s)", client.ID, sessionID, channel)

	go c.wsManager.SendLoop(client)
	c.wsManager.ReceiveLoop(context.Background(), client)
}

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

	if req.SessionID == "" {
		req.SessionID = generateSessionID()
	}

	if req.Channel == "" {
		req.Channel = "web"
	}

	startTime := time.Now()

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
			"session_id": req.SessionID,
			"answer":     answer.Content,
			"confidence": answer.Confidence,
			"sources":    answer.Sources,
			"actions":    answer.SuggestedActions,
			"duration":   duration,
			"timestamp":  time.Now().Unix(),
		},
	})
}

func (c *CustomerServiceController) GetHistory(ctx context.Context, hCtx *app.RequestContext) {
	sessionID := hCtx.Param("session_id")

	if sessionID == "" {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "session_id is required",
		})
		return
	}

	messages := []map[string]interface{}{}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"data":    messages,
	})
}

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

func (c *CustomerServiceController) CloseSession(ctx context.Context, hCtx *app.RequestContext) {
	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"message": "Session closed",
	})
}

func generateSessionID() string {
	return fmt.Sprintf("sess_%d", time.Now().UnixNano())
}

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

func parseURL(requestURI []byte) *url.URL {
	parsedURL, _ := url.Parse(string(requestURI))
	if parsedURL == nil {
		parsedURL = &url.URL{}
	}
	return parsedURL
}

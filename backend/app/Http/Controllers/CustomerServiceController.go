package controllers

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/clarkzhu2020/aidecms/pkg/css"
	"github.com/clarkzhu2020/aidecms/pkg/css/kb"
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

func (c *CustomerServiceController) ListDocuments(ctx context.Context, hCtx *app.RequestContext) {
	page, _ := strconv.Atoi(hCtx.Query("page"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(hCtx.Query("page_size"))
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}
	category := hCtx.Query("category")
	status := hCtx.Query("status")

	docs, total, err := c.engine.ListDocuments(ctx, category, status, page, pageSize)
	if err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"documents": docs,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

func (c *CustomerServiceController) GetDocument(ctx context.Context, hCtx *app.RequestContext) {
	id := hCtx.Param("id")
	if id == "" {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "document id is required",
		})
		return
	}

	doc, err := c.engine.GetDocument(ctx, id)
	if err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	if doc == nil {
		hCtx.JSON(404, map[string]interface{}{
			"success": false,
			"error":   "document not found",
		})
		return
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"data":    doc,
	})
}

func (c *CustomerServiceController) CreateDocument(ctx context.Context, hCtx *app.RequestContext) {
	var req struct {
		Title     string `json:"title" binding:"required"`
		Category  string `json:"category"`
		Tags      string `json:"tags"`
		Content   string `json:"content" binding:"required"`
		FileURL   string `json:"file_url"`
		FileType  string `json:"file_type"`
		FileSize  int64  `json:"file_size"`
		CreatedBy uint64 `json:"created_by"`
	}

	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "Invalid request: " + err.Error(),
		})
		return
	}

	doc := &kb.Document{
		Title:    req.Title,
		Category: req.Category,
		Tags:     req.Tags,
		Content:  req.Content,
		FileURL:  req.FileURL,
		FileType: req.FileType,
		FileSize: req.FileSize,
		Status:   "processing",
		Version:  1,
	}

	if req.CreatedBy > 0 {
		doc.CreatedBy = req.CreatedBy
	}

	if err := c.engine.CreateDocument(ctx, doc); err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"data":    doc,
	})
}

func (c *CustomerServiceController) UpdateDocument(ctx context.Context, hCtx *app.RequestContext) {
	id := hCtx.Param("id")
	if id == "" {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "document id is required",
		})
		return
	}

	var req map[string]interface{}
	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "Invalid request: " + err.Error(),
		})
		return
	}

	if err := c.engine.UpdateDocument(ctx, id, req); err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"message": "document updated",
	})
}

func (c *CustomerServiceController) DeleteDocument(ctx context.Context, hCtx *app.RequestContext) {
	id := hCtx.Param("id")
	if id == "" {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "document id is required",
		})
		return
	}

	if err := c.engine.DeleteDocument(ctx, id); err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"message": "document deleted",
	})
}

func (c *CustomerServiceController) IndexDocument(ctx context.Context, hCtx *app.RequestContext) {
	id := hCtx.Param("id")
	if id == "" {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "document id is required",
		})
		return
	}

	if err := c.engine.IndexDocument(ctx, id); err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"message": "document indexed",
	})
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

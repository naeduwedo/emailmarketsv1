package controllers

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/clarkzhu2020/aidecms/internal/app/models"
	"github.com/clarkzhu2020/aidecms/pkg/css"
	"github.com/clarkzhu2020/aidecms/pkg/css/kb"
	"github.com/clarkzhu2020/aidecms/pkg/css/parser"
	"github.com/clarkzhu2020/aidecms/pkg/database"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/adaptor"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/google/uuid"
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

	client, err := c.wsManager.Register(context.Background(), r.Header.Get("Authorization"), conn, sessionID, channel)
	if err != nil {
		hlog.Errorf("[CSS] Failed to register client: %v", err)
		return
	}
	defer c.wsManager.Unregister(client)

	hlog.Infof("[CSS] WebSocket connection established: %s (session: %s, channel: %s, user: %s)", client.ID, sessionID, channel, client.Username)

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

	messages, err := c.engine.GetConversationHistory(ctx, sessionID, 50)
	if err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   "failed to get history: " + err.Error(),
		})
		return
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"data":    messages,
	})
}

func (c *CustomerServiceController) GetStatus(ctx context.Context, hCtx *app.RequestContext) {
	stats, err := c.engine.GetStats(ctx)
	if err != nil {
		stats = c.engine.GetEngineStats()
	}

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
		"message": "document indexed successfully",
	})
}

func (c *CustomerServiceController) IndexAllDocuments(ctx context.Context, hCtx *app.RequestContext) {
	count, err := c.engine.IndexAllDocuments(ctx)
	if err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   err.Error(),
		})
		return
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("indexed %d documents", count),
		"count":   count,
	})
}

func (c *CustomerServiceController) KBSearch(ctx context.Context, hCtx *app.RequestContext) {
	query := hCtx.Query("q")
	if query == "" {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "query parameter 'q' is required",
		})
		return
	}

	topK, _ := strconv.Atoi(hCtx.Query("topk"))
	if topK <= 0 || topK > 20 {
		topK = 5
	}

	docs, err := c.engine.SearchKB(ctx, query, topK)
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
			"query":  query,
			"count":  len(docs),
			"result": docs,
		},
	})
}

func (c *CustomerServiceController) AskKB(ctx context.Context, hCtx *app.RequestContext) {
	var req struct {
		Question string `json:"question"`
		TopK     int    `json:"topk"`
	}

	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "invalid request: " + err.Error(),
		})
		return
	}

	if req.Question == "" {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "question is required",
		})
		return
	}

	if req.TopK <= 0 || req.TopK > 10 {
		req.TopK = 5
	}

	answer, sources, err := c.engine.AskWithKB(ctx, req.Question, req.TopK)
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
			"answer":  answer,
			"sources": sources,
		},
	})
}

// UploadKBFiles 上传文件并解析为知识库文档
func (c *CustomerServiceController) UploadKBFiles(ctx context.Context, hCtx *app.RequestContext) {
	form, err := hCtx.MultipartForm()
	if err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "Failed to parse form data",
		})
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "No files uploaded",
		})
		return
	}

	// 获取公共存储目录
	publicPath := os.Getenv("PUBLIC_STORAGE_PATH")
	if publicPath == "" {
		publicPath = "./public"
	}
	ragPath := filepath.Join(publicPath, "rag")

	// 确保rag目录存在
	if err := os.MkdirAll(ragPath, 0755); err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   "Failed to create storage directory",
		})
		return
	}

	// 保存文件到本地并记录
	savedFilePaths := make([]string, 0)
	savedFileExts := make([]string, 0)
	for _, fileHeader := range files {
		srcFile, err := fileHeader.Open()
		if err != nil {
			hlog.Errorf("Failed to open uploaded file: %v", err)
			continue
		}

		// 生成唯一文件名
		ext := filepath.Ext(fileHeader.Filename)
		newFilename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
		dstPath := filepath.Join(ragPath, newFilename)

		dstFile, err := os.Create(dstPath)
		if err != nil {
			srcFile.Close()
			hlog.Errorf("Failed to create destination file: %v", err)
			continue
		}

		if _, err := io.Copy(dstFile, srcFile); err != nil {
			srcFile.Close()
			dstFile.Close()
			hlog.Errorf("Failed to save file: %v", err)
			continue
		}

		srcFile.Close()
		dstFile.Close()

		// 设置文件权限
		os.Chmod(dstPath, 0644)

		savedFilePaths = append(savedFilePaths, dstPath)
		savedFileExts = append(savedFileExts, ext)
		hlog.Infof("File saved to: %s", dstPath)
	}

	// 解析文件内容
	documents, parseErrors, parseErr := parser.ParseUploadedFiles(files)

	hlog.Infof("[UploadKBFiles] Parsed %d documents from %d files, errors: %v, parseErr: %v", len(documents), len(files), parseErrors, parseErr)

	if parseErr != nil && len(documents) == 0 {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "Failed to parse files",
			"details": parseErrors,
		})
		return
	}

	title := hCtx.PostForm("title")
	if title == "" {
		title = fmt.Sprintf("文档_%s", time.Now().Format("20060102150405"))
	}

	category := hCtx.PostForm("category")

	createdDocs := make([]*kb.Document, 0)

	hlog.Infof("[UploadKBFiles] Starting to create %d documents", len(documents))

	for i, doc := range documents {
		fileURL := ""
		fileType := ""
		if i < len(savedFilePaths) {
			relPath, _ := filepath.Rel(publicPath, savedFilePaths[i])
			fileURL = "/public/" + relPath
			fileType = strings.ToLower(savedFileExts[i])
		}

		kbDoc := &kb.Document{
			Title:    doc.Title,
			Category: category,
			Tags:     "",
			Content:  doc.Content,
			FileURL:  fileURL,
			FileType: fileType,
			Status:   "processing",
		}

		hlog.Infof("[UploadKBFiles] Creating document: title=%s, content_len=%d", kbDoc.Title, len(kbDoc.Content))

		if err := c.engine.CreateDocument(ctx, kbDoc); err != nil {
			hlog.Errorf("[UploadKBFiles] Failed to create KB document: %v", err)
			continue
		}

		hlog.Infof("[UploadKBFiles] Successfully created document with ID: %s", kbDoc.ID)
		createdDocs = append(createdDocs, kbDoc)
	}

	hCtx.JSON(200, map[string]interface{}{
		"success":   true,
		"documents": createdDocs,
		"errors":    parseErrors,
		"count":     len(createdDocs),
		"message":   fmt.Sprintf("Successfully processed %d file(s)", len(createdDocs)),
	})
}

// CreateDocumentWithContent 创建知识库文档（支持直接传入内容）
func (c *CustomerServiceController) CreateDocumentWithContent(ctx context.Context, hCtx *app.RequestContext) {
	var req struct {
		Title    string `json:"title"`
		Category string `json:"category"`
		Tags     string `json:"tags"`
		Content  string `json:"content"`
		FileURL  string `json:"file_url"`
	}

	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "invalid request data",
		})
		return
	}

	if req.Title == "" || req.Content == "" {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "title and content are required",
		})
		return
	}

	kbDoc := &kb.Document{
		Title:    req.Title,
		Category: req.Category,
		Tags:     req.Tags,
		Content:  req.Content,
		FileURL:  req.FileURL,
		Status:   "processing",
	}

	if err := c.engine.CreateDocument(ctx, kbDoc); err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   "failed to create document",
		})
		return
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"data":    kbDoc,
	})
}

// ListAgents 获取客服列表
func (c *CustomerServiceController) ListAgents(ctx context.Context, hCtx *app.RequestContext) {
	db := database.GetDB()

	page, _ := strconv.Atoi(string(hCtx.Query("page")))
	if page < 1 {
		page = 1
	}
	perPage, _ := strconv.Atoi(string(hCtx.Query("page_size")))
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	status := string(hCtx.Query("status"))

	query := db.Model(&models.CSAgent{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	query.Count(&total)

	var agents []models.CSAgent
	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("created_at DESC").Find(&agents).Error; err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   "failed to fetch agents",
		})
		return
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"agents":    agents,
			"total":     total,
			"page":      page,
			"page_size": perPage,
		},
	})
}

// CreateAgent 创建客服
func (c *CustomerServiceController) CreateAgent(ctx context.Context, hCtx *app.RequestContext) {
	var req struct {
		UserID        uint64 `json:"user_id"`
		Nickname      string `json:"nickname"`
		Avatar        string `json:"avatar"`
		MaxConcurrent int    `json:"max_concurrent"`
	}

	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "invalid request data",
		})
		return
	}

	db := database.GetDB()

	var existing models.CSAgent
	if err := db.Where("user_id = ?", req.UserID).First(&existing).Error; err == nil {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "agent already exists for this user",
		})
		return
	}

	maxConcurrent := req.MaxConcurrent
	if maxConcurrent == 0 {
		maxConcurrent = 5
	}

	agent := &models.CSAgent{
		UserID:        req.UserID,
		Nickname:      req.Nickname,
		Avatar:        req.Avatar,
		Status:        "offline",
		MaxConcurrent: maxConcurrent,
	}

	if err := db.Create(agent).Error; err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   "failed to create agent",
		})
		return
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"data":    agent,
	})
}

// UpdateAgent 更新客服
func (c *CustomerServiceController) UpdateAgent(ctx context.Context, hCtx *app.RequestContext) {
	idStr := hCtx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "invalid agent id",
		})
		return
	}

	var req struct {
		Nickname      string `json:"nickname"`
		Avatar        string `json:"avatar"`
		Status        string `json:"status"`
		MaxConcurrent int    `json:"max_concurrent"`
	}

	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "invalid request data",
		})
		return
	}

	db := database.GetDB()

	var agent models.CSAgent
	if err := db.First(&agent, id).Error; err != nil {
		hCtx.JSON(404, map[string]interface{}{
			"success": false,
			"error":   "agent not found",
		})
		return
	}

	updates := make(map[string]interface{})
	if req.Nickname != "" {
		updates["nickname"] = req.Nickname
	}
	if req.Avatar != "" {
		updates["avatar"] = req.Avatar
	}
	if req.Status != "" {
		updates["status"] = req.Status
	}
	if req.MaxConcurrent > 0 {
		updates["max_concurrent"] = req.MaxConcurrent
	}

	if err := db.Model(&agent).Updates(updates).Error; err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   "failed to update agent",
		})
		return
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"data":    agent,
	})
}

// DeleteAgent 删除客服
func (c *CustomerServiceController) DeleteAgent(ctx context.Context, hCtx *app.RequestContext) {
	idStr := hCtx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "invalid agent id",
		})
		return
	}

	db := database.GetDB()

	if err := db.Delete(&models.CSAgent{}, id).Error; err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   "failed to delete agent",
		})
		return
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
	})
}

// ListSessions 获取会话列表
func (c *CustomerServiceController) ListSessions(ctx context.Context, hCtx *app.RequestContext) {
	db := database.GetDB()

	page, _ := strconv.Atoi(string(hCtx.Query("page")))
	if page < 1 {
		page = 1
	}
	perPage, _ := strconv.Atoi(string(hCtx.Query("page_size")))
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	status := string(hCtx.Query("status"))

	query := db.Model(&models.CSSSession{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	var total int64
	query.Count(&total)

	var sessions []models.CSSSession
	offset := (page - 1) * perPage
	if err := query.Offset(offset).Limit(perPage).Order("last_active_at DESC").Find(&sessions).Error; err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   "failed to fetch sessions",
		})
		return
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"sessions":  sessions,
			"total":     total,
			"page":      page,
			"page_size": perPage,
		},
	})
}

// GetSession 获取单个会话
func (c *CustomerServiceController) GetSession(ctx context.Context, hCtx *app.RequestContext) {
	sessionID := hCtx.Param("session_id")
	if sessionID == "" {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "session_id is required",
		})
		return
	}

	db := database.GetDB()

	var session models.CSSSession
	if err := db.Where("id = ?", sessionID).First(&session).Error; err != nil {
		hCtx.JSON(404, map[string]interface{}{
			"success": false,
			"error":   "session not found",
		})
		return
	}

	var messages []models.CSSMessage
	if err := db.Where("session_id = ?", sessionID).Order("created_at ASC").Find(&messages).Error; err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   "failed to fetch messages",
		})
		return
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"session":  session,
			"messages": messages,
		},
	})
}

// AssignSession 分配会话给客服
func (c *CustomerServiceController) AssignSession(ctx context.Context, hCtx *app.RequestContext) {
	sessionID := hCtx.Param("session_id")
	if sessionID == "" {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "session_id is required",
		})
		return
	}

	var req struct {
		AgentID uint64 `json:"agent_id"`
	}

	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "invalid request data",
		})
		return
	}

	db := database.GetDB()

	var session models.CSSSession
	if err := db.Where("id = ?", sessionID).First(&session).Error; err != nil {
		hCtx.JSON(404, map[string]interface{}{
			"success": false,
			"error":   "session not found",
		})
		return
	}

	var agent models.CSAgent
	if err := db.First(&agent, req.AgentID).Error; err != nil {
		hCtx.JSON(404, map[string]interface{}{
			"success": false,
			"error":   "agent not found",
		})
		return
	}

	session.AssignedTo = &req.AgentID
	session.Status = "assigned"
	if err := db.Save(&session).Error; err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   "failed to assign session",
		})
		return
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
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

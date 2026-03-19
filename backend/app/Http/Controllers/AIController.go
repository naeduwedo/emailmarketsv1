package controllers

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/clarkzhu2020/aidecms/pkg/ai"
	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/hlog"
)

// AIController AI控制器
type AIController struct {
	manager *ai.Manager
}

// NewAIController 创建AI控制器
func NewAIController(manager *ai.Manager) *AIController {
	return &AIController{
		manager: manager,
	}
}

// ChatRequest 聊天请求
type ChatRequest struct {
	Message     string                 `json:"message" binding:"required"`
	Model       string                 `json:"model,omitempty"`
	Temperature *float64               `json:"temperature,omitempty"`
	MaxTokens   *int                   `json:"max_tokens,omitempty"`
	Stream      bool                   `json:"stream,omitempty"`
	Context     []*ai.Message          `json:"context,omitempty"`
	Options     map[string]interface{} `json:"options,omitempty"`
}

// ChatResponse 聊天响应
type ChatResponse struct {
	Message string    `json:"message"`
	Usage   *ai.Usage `json:"usage,omitempty"`
	Model   string    `json:"model"`
}

// Chat 聊天接口
func (c *AIController) Chat(ctx context.Context, hCtx *app.RequestContext) {
	var req ChatRequest
	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"error": "Invalid request format: " + err.Error(),
		})
		return
	}

	// 选择客户端
	clientName := req.Model
	if clientName == "" {
		clientName = c.manager.GetDefault()
	}

	client, err := c.manager.GetClient(clientName)
	if err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"error": "Model not available: " + err.Error(),
		})
		return
	}

	// 构建消息
	messages := []*ai.Message{}
	if req.Context != nil {
		messages = append(messages, req.Context...)
	}
	messages = append(messages, &ai.Message{
		Role:    "user",
		Content: req.Message,
	})

	// 构建聊天请求
	chatReq := &ai.ChatRequest{
		Messages:    messages,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
		Stream:      req.Stream,
	}

	// 处理流式请求
	if req.Stream {
		c.handleStreamChat(ctx, hCtx, client, chatReq, clientName)
		return
	}

	// 执行聊天
	response, err := client.Chat(ctx, chatReq)
	if err != nil {
		hlog.CtxErrorf(ctx, "chat failed: %v", err)
		hCtx.JSON(500, map[string]interface{}{
			"error": "Chat failed",
		})
		return
	}

	// 返回响应
	hCtx.JSON(200, ChatResponse{
		Message: response.Message.Content,
		Usage:   response.Usage,
		Model:   clientName,
	})
}

// handleStreamChat 处理流式聊天
func (c *AIController) handleStreamChat(ctx context.Context, hCtx *app.RequestContext, client *ai.Client, req *ai.ChatRequest, modelName string) {
	// 设置SSE响应头
	hCtx.Header("Content-Type", "text/event-stream")
	hCtx.Header("Cache-Control", "no-cache")
	hCtx.Header("Connection", "keep-alive")
	hCtx.Header("Access-Control-Allow-Origin", "*")

	// 获取流式响应
	responseCh, errorCh := client.StreamChat(ctx, req)

	for {
		select {
		case response, ok := <-responseCh:
			if !ok {
				// 发送结束事件
				hCtx.Write([]byte("data: [DONE]\n\n"))
				hCtx.Flush()
				return
			}

			// 构建流式响应
			streamResp := map[string]interface{}{
				"message": response.Message, // response.Message 已经是字符串
				"model":   modelName,
			}

			data, _ := json.Marshal(streamResp)
			hCtx.Write([]byte(fmt.Sprintf("data: %s\n\n", data)))
			hCtx.Flush()

		case err := <-errorCh:
			if err != nil {
				hlog.CtxErrorf(ctx, "stream chat error: %v", err)
				errorData, _ := json.Marshal(map[string]string{"error": err.Error()})
				hCtx.Write([]byte(fmt.Sprintf("data: %s\n\n", errorData)))
				hCtx.Flush()
				return
			}

		case <-ctx.Done():
			return
		}
	}
}

// CompletionRequest 补全请求
type CompletionRequest struct {
	Prompt      string                 `json:"prompt" binding:"required"`
	Model       string                 `json:"model,omitempty"`
	Temperature *float64               `json:"temperature,omitempty"`
	MaxTokens   *int                   `json:"max_tokens,omitempty"`
	Options     map[string]interface{} `json:"options,omitempty"`
}

// CompletionResponse 补全响应
type CompletionResponse struct {
	Text  string `json:"text"`
	Model string `json:"model"`
}

// Completion 文本补全接口
func (c *AIController) Completion(ctx context.Context, hCtx *app.RequestContext) {
	var req CompletionRequest
	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"error": "Invalid request format: " + err.Error(),
		})
		return
	}

	// 选择客户端
	clientName := req.Model
	if clientName == "" {
		clientName = c.manager.GetDefault()
	}

	client, err := c.manager.GetClient(clientName)
	if err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"error": "Model not available: " + err.Error(),
		})
		return
	}

	// 构建选项
	options := []ai.Option{}
	if req.Temperature != nil {
		options = append(options, ai.WithTemperature(*req.Temperature))
	}
	if req.MaxTokens != nil {
		options = append(options, ai.WithMaxTokens(*req.MaxTokens))
	}

	// 执行补全
	result, err := client.CreateCompletion(ctx, req.Prompt, options...)
	if err != nil {
		hlog.CtxErrorf(ctx, "completion failed: %v", err)
		hCtx.JSON(500, map[string]interface{}{
			"error": "Completion failed",
		})
		return
	}

	// 返回响应
	hCtx.JSON(200, CompletionResponse{
		Text:  result,
		Model: clientName,
	})
}

// EmbeddingRequest 嵌入请求
type EmbeddingRequest struct {
	Input []string `json:"input" binding:"required"`
	Model string   `json:"model,omitempty"`
}

// EmbeddingResponse 嵌入响应
type EmbeddingResponse struct {
	Embeddings [][]float64 `json:"embeddings"`
	Model      string      `json:"model"`
}

// Embedding 生成嵌入向量
func (c *AIController) Embedding(ctx context.Context, hCtx *app.RequestContext) {
	var req EmbeddingRequest
	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"error": "Invalid request format: " + err.Error(),
		})
		return
	}

	// 选择客户端
	clientName := req.Model
	if clientName == "" {
		clientName = c.manager.GetDefault()
	}

	client, err := c.manager.GetClient(clientName)
	if err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"error": "Model not available: " + err.Error(),
		})
		return
	}

	// 生成嵌入向量
	embeddings, err := client.CreateEmbedding(ctx, req.Input)
	if err != nil {
		hlog.CtxErrorf(ctx, "embedding failed: %v", err)
		hCtx.JSON(500, map[string]interface{}{
			"error": "Embedding failed",
		})
		return
	}

	// 返回响应
	hCtx.JSON(200, EmbeddingResponse{
		Embeddings: embeddings,
		Model:      clientName,
	})
}

// Models 获取可用模型列表
func (c *AIController) Models(ctx context.Context, hCtx *app.RequestContext) {
	models := c.manager.ListClients()

	modelList := make([]map[string]interface{}, 0, len(models))
	for _, name := range models {
		config, err := c.manager.GetConfig(name)
		if err != nil {
			continue
		}

		modelInfo := map[string]interface{}{
			"id":       name,
			"provider": config.Provider,
			"model":    config.Model,
		}
		modelList = append(modelList, modelInfo)
	}

	hCtx.JSON(200, map[string]interface{}{
		"models":  modelList,
		"default": c.manager.GetDefault(),
	})
}

// Health AI服务健康检查
func (c *AIController) Health(ctx context.Context, hCtx *app.RequestContext) {
	models := c.manager.ListClients()

	status := map[string]interface{}{
		"status":           "healthy",
		"models":           len(models),
		"available_models": models,
	}

	// 检查默认模型是否可用
	if defaultModel := c.manager.GetDefault(); defaultModel != "" {
		if _, err := c.manager.GetClient(defaultModel); err != nil {
			status["status"] = "degraded"
			status["error"] = "Default model unavailable"
		}
	}

	hCtx.JSON(200, status)
}

// ConversationRequest 对话请求
type ConversationRequest struct {
	SessionID string `json:"session_id" binding:"required"`
	Message   string `json:"message" binding:"required"`
	Model     string `json:"model,omitempty"`
	MaxLen    *int   `json:"max_len,omitempty"`
	Clear     bool   `json:"clear,omitempty"`
}

// ConversationResponse 对话响应
type ConversationResponse struct {
	Message   string        `json:"message"`
	SessionID string        `json:"session_id"`
	History   []*ai.Message `json:"history,omitempty"`
	Model     string        `json:"model"`
}

// conversations 存储对话上下文（实际应该用数据库或缓存）
var conversations = make(map[string]*ai.ConversationClient)

// Conversation 对话接口（保持上下文）
func (c *AIController) Conversation(ctx context.Context, hCtx *app.RequestContext) {
	var req ConversationRequest
	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"error": "Invalid request format: " + err.Error(),
		})
		return
	}

	// 选择客户端
	clientName := req.Model
	if clientName == "" {
		clientName = c.manager.GetDefault()
	}

	// 获取或创建对话客户端
	conversationClient, err := c.getOrCreateConversationClient(req.SessionID, clientName, req.MaxLen)
	if err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"error": "Failed to create conversation client: " + err.Error(),
		})
		return
	}

	// 如果请求清空历史
	if req.Clear {
		conversationClient.ClearHistory()
		hCtx.JSON(200, map[string]interface{}{
			"message":    "History cleared",
			"session_id": req.SessionID,
		})
		return
	}

	// 执行对话
	response, err := conversationClient.Chat(ctx, req.Message)
	if err != nil {
		hlog.CtxErrorf(ctx, "conversation failed: %v", err)
		hCtx.JSON(500, map[string]interface{}{
			"error": "Conversation failed",
		})
		return
	}

	// 返回响应
	resp := ConversationResponse{
		Message:   response,
		SessionID: req.SessionID,
		Model:     clientName,
	}

	// 如果请求包含历史记录
	if strings.ToLower(hCtx.Query("include_history")) == "true" {
		resp.History = conversationClient.GetHistory()
	}

	hCtx.JSON(200, resp)
}

// getOrCreateConversationClient 获取或创建对话客户端
func (c *AIController) getOrCreateConversationClient(sessionID, clientName string, maxLen *int) (*ai.ConversationClient, error) {
	key := fmt.Sprintf("%s:%s", sessionID, clientName)

	if client, exists := conversations[key]; exists {
		return client, nil
	}

	// 获取AI客户端
	manager := c.manager
	_, err := manager.GetClient(clientName)
	if err != nil {
		return nil, err
	}

	// 创建Eino客户端（这里需要根据实际情况创建）
	config, err := manager.GetConfig(clientName)
	if err != nil {
		return nil, err
	}

	modelConfig := &ai.ModelConfig{
		Name:        clientName,
		Provider:    ai.ProviderType(config.Provider),
		APIKey:      config.APIKey,
		Model:       config.Model,
		Temperature: config.Temperature,
		MaxTokens:   config.MaxTokens,
	}

	einoClient, err := ai.NewEinoClient(modelConfig)
	if err != nil {
		return nil, err
	}

	// 设置最大上下文长度
	contextLen := 50 // 默认50条消息
	if maxLen != nil && *maxLen > 0 {
		contextLen = *maxLen
	}

	conversationClient := ai.NewConversationClient(einoClient, contextLen)
	conversations[key] = conversationClient

	return conversationClient, nil
}

// GetConversationHistory 获取对话历史
func (c *AIController) GetConversationHistory(ctx context.Context, hCtx *app.RequestContext) {
	sessionID := hCtx.Param("session_id")
	if sessionID == "" {
		hCtx.JSON(400, map[string]interface{}{
			"error": "Session ID is required",
		})
		return
	}

	clientName := hCtx.Query("model")
	if clientName == "" {
		clientName = c.manager.GetDefault()
	}

	key := fmt.Sprintf("%s:%s", sessionID, clientName)

	if client, exists := conversations[key]; exists {
		history := client.GetHistory()
		hCtx.JSON(200, map[string]interface{}{
			"session_id": sessionID,
			"model":      clientName,
			"history":    history,
			"count":      len(history),
		})
	} else {
		hCtx.JSON(404, map[string]interface{}{
			"error": "Conversation not found",
		})
	}
}

// ClearConversationHistory 清空对话历史
func (c *AIController) ClearConversationHistory(ctx context.Context, hCtx *app.RequestContext) {
	sessionID := hCtx.Param("session_id")
	if sessionID == "" {
		hCtx.JSON(400, map[string]interface{}{
			"error": "Session ID is required",
		})
		return
	}

	clientName := hCtx.Query("model")
	if clientName == "" {
		clientName = c.manager.GetDefault()
	}

	key := fmt.Sprintf("%s:%s", sessionID, clientName)

	if client, exists := conversations[key]; exists {
		client.ClearHistory()
		hCtx.JSON(200, map[string]interface{}{
			"message":    "History cleared",
			"session_id": sessionID,
		})
	} else {
		hCtx.JSON(404, map[string]interface{}{
			"error": "Conversation not found",
		})
	}
}

// AdminAIConfigRequest AI配置请求
type AdminAIConfigRequest struct {
	DefaultProvider string                     `json:"default_provider"`
	Providers       map[string]*ProviderConfig `json:"providers"`
}

// ProviderConfig 提供商配置
type ProviderConfig struct {
	APIKey      string  `json:"api_key"`
	APIBase     string  `json:"api_base"`
	Model       string  `json:"model"`
	Temperature float64 `json:"temperature"`
	MaxTokens   int     `json:"max_tokens"`
}

// GetAIConfig 获取AI配置
func (c *AIController) GetAIConfig(ctx context.Context, hCtx *app.RequestContext) {
	config := map[string]interface{}{
		"default_provider": getEnv("AI_DEFAULT_PROVIDER", "ollama"),
		"providers": map[string]interface{}{
			"ollama": map[string]interface{}{
				"api_key":     getEnv("OLLAMA_API_KEY", "ollama"),
				"api_base":    getEnv("OLLAMA_API_BASE", "http://localhost:11434"),
				"model":       getEnv("OLLAMA_MODEL", ""),
				"temperature": getEnvFloat("OLLAMA_TEMPERATURE", 0.7),
				"max_tokens":  getEnvInt("OLLAMA_MAX_TOKENS", 2000),
			},
		},
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"data":    config,
	})
}

// SaveAIConfig 保存AI配置
func (c *AIController) SaveAIConfig(ctx context.Context, hCtx *app.RequestContext) {
	var req AdminAIConfigRequest
	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "Invalid request: " + err.Error(),
		})
		return
	}

	envPath := filepath.Join("config", "ai.env")
	os.MkdirAll(filepath.Dir(envPath), 0755)

	var lines []string
	lines = append(lines, "# AI Configuration")
	lines = append(lines, "# Generated by Admin Panel")

	if req.DefaultProvider != "" {
		lines = append(lines, fmt.Sprintf("AI_DEFAULT_PROVIDER=%s", req.DefaultProvider))
	}

	if req.Providers != nil {
		if ollama, ok := req.Providers["ollama"]; ok {
			if ollama.APIKey != "" {
				lines = append(lines, fmt.Sprintf("OLLAMA_API_KEY=%s", ollama.APIKey))
			}
			if ollama.APIBase != "" {
				lines = append(lines, fmt.Sprintf("OLLAMA_API_BASE=%s", ollama.APIBase))
			}
			if ollama.Model != "" {
				lines = append(lines, fmt.Sprintf("OLLAMA_MODEL=%s", ollama.Model))
			}
			lines = append(lines, fmt.Sprintf("OLLAMA_TEMPERATURE=%f", ollama.Temperature))
			lines = append(lines, fmt.Sprintf("OLLAMA_MAX_TOKENS=%d", ollama.MaxTokens))
		}
	}

	content := strings.Join(lines, "\n")
	if err := os.WriteFile(envPath, []byte(content), 0644); err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   "Failed to save config: " + err.Error(),
		})
		return
	}

	updateEnvFile(envPath, req)

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"message": "AI configuration saved successfully",
	})
}

// CSSConfigRequest CSS配置请求
type CSSConfigRequest struct {
	Enabled             bool    `json:"enabled"`
	Model               string  `json:"model"`
	Temperature         float64 `json:"temperature"`
	MaxTokens           int     `json:"max_tokens"`
	ConfidenceThreshold float64 `json:"confidence_threshold"`
	MaxHistory          int     `json:"max_history"`
	SessionTimeout      int     `json:"session_timeout"`
}

// GetCSSConfig 获取CSS配置
func (c *AIController) GetCSSConfig(ctx context.Context, hCtx *app.RequestContext) {
	config := map[string]interface{}{
		"enabled":              getEnvBool("CSS_ENABLED", true),
		"model":                getEnv("CSS_DEFAULT_MODEL", "ollama"),
		"temperature":          getEnvFloat("CSS_TEMPERATURE", 0.7),
		"max_tokens":           getEnvInt("CSS_MAX_TOKENS", 2000),
		"confidence_threshold": getEnvFloat("CSS_CONFIDENCE_THRESHOLD", 0.6),
		"max_history":          getEnvInt("CSS_MAX_HISTORY", 10),
		"session_timeout":      getEnvInt("CSS_SESSION_TIMEOUT", 1800),
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"data":    config,
	})
}

// SaveCSSConfig 保存CSS配置
func (c *AIController) SaveCSSConfig(ctx context.Context, hCtx *app.RequestContext) {
	var req CSSConfigRequest
	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "Invalid request: " + err.Error(),
		})
		return
	}

	envPath := filepath.Join("config", "css.env")
	os.MkdirAll(filepath.Dir(envPath), 0755)

	lines := []string{
		"# CSS Configuration",
		"# Generated by Admin Panel",
		fmt.Sprintf("CSS_ENABLED=%t", req.Enabled),
		fmt.Sprintf("CSS_DEFAULT_MODEL=%s", req.Model),
		fmt.Sprintf("CSS_TEMPERATURE=%f", req.Temperature),
		fmt.Sprintf("CSS_MAX_TOKENS=%d", req.MaxTokens),
		fmt.Sprintf("CSS_CONFIDENCE_THRESHOLD=%f", req.ConfidenceThreshold),
		fmt.Sprintf("CSS_MAX_HISTORY=%d", req.MaxHistory),
		fmt.Sprintf("CSS_SESSION_TIMEOUT=%d", req.SessionTimeout),
	}

	content := strings.Join(lines, "\n")
	if err := os.WriteFile(envPath, []byte(content), 0644); err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   "Failed to save config: " + err.Error(),
		})
		return
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"message": "CSS configuration saved successfully",
	})
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	envFiles := []string{"ai.env", "css.env", "mail.env", "security.env"}
	for _, envFile := range envFiles {
		envPath := filepath.Join("config", envFile)
		if data, err := os.ReadFile(envPath); err == nil {
			lines := strings.Split(string(data), "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				if line == "" || strings.HasPrefix(line, "#") {
					continue
				}
				if strings.HasPrefix(line, key+"=") {
					value := strings.TrimPrefix(line, key+"=")
					if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
						value = value[1 : len(value)-1]
					}
					return value
				}
			}
		}
	}

	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	val := getEnv(key, "")
	if val == "" {
		return defaultValue
	}
	var result int
	fmt.Sscanf(val, "%d", &result)
	return result
}

func getEnvFloat(key string, defaultValue float64) float64 {
	val := getEnv(key, "")
	if val == "" {
		return defaultValue
	}
	var result float64
	fmt.Sscanf(val, "%f", &result)
	return result
}

func getEnvBool(key string, defaultValue bool) bool {
	val := getEnv(key, "")
	if val == "" {
		return defaultValue
	}
	return strings.ToLower(val) == "true" || val == "1"
}

func updateEnvFile(_ string, req AdminAIConfigRequest) {
	envFile := ".env"
	if _, err := os.Stat(envFile); os.IsNotExist(err) {
		return
	}

	data, err := os.ReadFile(envFile)
	if err != nil {
		return
	}

	content := string(data)

	if req.Providers != nil {
		if ollama, ok := req.Providers["ollama"]; ok {
			content = updateEnvValue(content, "OLLAMA_API_KEY", ollama.APIKey)
			content = updateEnvValue(content, "OLLAMA_API_BASE", ollama.APIBase)
			content = updateEnvValue(content, "OLLAMA_MODEL", ollama.Model)
			content = updateEnvValue(content, "OLLAMA_TEMPERATURE", fmt.Sprintf("%f", ollama.Temperature))
			content = updateEnvValue(content, "OLLAMA_MAX_TOKENS", fmt.Sprintf("%d", ollama.MaxTokens))
		}
	}

	os.WriteFile(envFile, []byte(content), 0644)
}

func updateEnvValue(content, key, value string) string {
	lines := strings.Split(content, "\n")
	found := false

	for i, line := range lines {
		if strings.HasPrefix(line, key+"=") {
			lines[i] = fmt.Sprintf("%s=%s", key, value)
			found = true
			break
		}
	}

	if !found {
		lines = append(lines, fmt.Sprintf("%s=%s", key, value))
	}

	return strings.Join(lines, "\n")
}

// MailConfigRequest 邮件配置请求
type MailConfigRequest struct {
	SMTPServer  string `json:"smtp_server"`
	SMTPPort    int    `json:"smtp_port"`
	Encryption  string `json:"encryption"`
	SenderEmail string `json:"sender_email"`
	SenderName  string `json:"sender_name"`
	Username    string `json:"username"`
	Password    string `json:"password"`
}

// GetMailConfig 获取邮件配置
func (c *AIController) GetMailConfig(ctx context.Context, hCtx *app.RequestContext) {
	config := map[string]interface{}{
		"smtp_server":  getEnv("MAIL_HOST", "mailhog"),
		"smtp_port":    getEnvInt("MAIL_PORT", 1025),
		"encryption":   getEnv("MAIL_ENCRYPTION", "tls"),
		"sender_email": getEnv("MAIL_FROM_ADDRESS", ""),
		"sender_name":  getEnv("MAIL_FROM_NAME", ""),
		"username":     getEnv("MAIL_USERNAME", ""),
		"password":     getEnv("MAIL_PASSWORD", ""),
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"data":    config,
	})
}

// SaveMailConfig 保存邮件配置
func (c *AIController) SaveMailConfig(ctx context.Context, hCtx *app.RequestContext) {
	var req MailConfigRequest
	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "Invalid request: " + err.Error(),
		})
		return
	}

	envPath := filepath.Join("config", "mail.env")
	os.MkdirAll(filepath.Dir(envPath), 0755)

	lines := []string{
		"# Mail Configuration",
		"# Generated by Admin Panel",
		fmt.Sprintf("MAIL_HOST=%s", req.SMTPServer),
		fmt.Sprintf("MAIL_PORT=%d", req.SMTPPort),
		fmt.Sprintf("MAIL_ENCRYPTION=%s", req.Encryption),
		fmt.Sprintf("MAIL_FROM_ADDRESS=%s", req.SenderEmail),
		fmt.Sprintf("MAIL_FROM_NAME=%s", req.SenderName),
		fmt.Sprintf("MAIL_USERNAME=%s", req.Username),
		fmt.Sprintf("MAIL_PASSWORD=%s", req.Password),
	}

	content := strings.Join(lines, "\n")
	if err := os.WriteFile(envPath, []byte(content), 0644); err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   "Failed to save config: " + err.Error(),
		})
		return
	}

	updateEnvFileMail(envPath, req)

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"message": "Mail configuration saved successfully",
	})
}

func updateEnvFileMail(_ string, req MailConfigRequest) {
	envFile := ".env"
	if _, err := os.Stat(envFile); os.IsNotExist(err) {
		return
	}

	data, err := os.ReadFile(envFile)
	if err != nil {
		return
	}

	content := string(data)
	content = updateEnvValue(content, "MAIL_HOST", req.SMTPServer)
	content = updateEnvValue(content, "MAIL_PORT", fmt.Sprintf("%d", req.SMTPPort))
	content = updateEnvValue(content, "MAIL_ENCRYPTION", req.Encryption)
	content = updateEnvValue(content, "MAIL_FROM_ADDRESS", req.SenderEmail)
	content = updateEnvValue(content, "MAIL_FROM_NAME", req.SenderName)
	content = updateEnvValue(content, "MAIL_USERNAME", req.Username)
	content = updateEnvValue(content, "MAIL_PASSWORD", req.Password)

	os.WriteFile(envFile, []byte(content), 0644)
}

// SecurityConfigRequest 安全配置请求
type SecurityConfigRequest struct {
	LoginAttempts     int  `json:"login_attempts"`
	LockoutDuration   int  `json:"lockout_duration"`
	MinPasswordLength int  `json:"min_password_length"`
	RequireUppercase  bool `json:"require_uppercase"`
	RequireLowercase  bool `json:"require_lowercase"`
	RequireNumbers    bool `json:"require_numbers"`
	RequireSymbols    bool `json:"require_symbols"`
	SessionTimeout    int  `json:"session_timeout"`
	TwoFactorAuth     bool `json:"two_factor_auth"`
}

// GetSecurityConfig 获取安全配置
func (c *AIController) GetSecurityConfig(ctx context.Context, hCtx *app.RequestContext) {
	config := map[string]interface{}{
		"login_attempts":      getEnvInt("SECURITY_LOGIN_ATTEMPTS", 5),
		"lockout_duration":    getEnvInt("SECURITY_LOCKOUT_DURATION", 30),
		"min_password_length": getEnvInt("SECURITY_MIN_PASSWORD_LENGTH", 8),
		"require_uppercase":   getEnvBool("SECURITY_REQUIRE_UPPERCASE", true),
		"require_lowercase":   getEnvBool("SECURITY_REQUIRE_LOWERCASE", true),
		"require_numbers":     getEnvBool("SECURITY_REQUIRE_NUMBERS", true),
		"require_symbols":     getEnvBool("SECURITY_REQUIRE_SYMBOLS", false),
		"session_timeout":     getEnvInt("SECURITY_SESSION_TIMEOUT", 30),
		"two_factor_auth":     getEnvBool("SECURITY_TWO_FACTOR_AUTH", false),
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"data":    config,
	})
}

// SaveSecurityConfig 保存安全配置
func (c *AIController) SaveSecurityConfig(ctx context.Context, hCtx *app.RequestContext) {
	var req SecurityConfigRequest
	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "Invalid request: " + err.Error(),
		})
		return
	}

	envPath := filepath.Join("config", "security.env")
	os.MkdirAll(filepath.Dir(envPath), 0755)

	lines := []string{
		"# Security Configuration",
		"# Generated by Admin Panel",
		fmt.Sprintf("SECURITY_LOGIN_ATTEMPTS=%d", req.LoginAttempts),
		fmt.Sprintf("SECURITY_LOCKOUT_DURATION=%d", req.LockoutDuration),
		fmt.Sprintf("SECURITY_MIN_PASSWORD_LENGTH=%d", req.MinPasswordLength),
		fmt.Sprintf("SECURITY_REQUIRE_UPPERCASE=%t", req.RequireUppercase),
		fmt.Sprintf("SECURITY_REQUIRE_LOWERCASE=%t", req.RequireLowercase),
		fmt.Sprintf("SECURITY_REQUIRE_NUMBERS=%t", req.RequireNumbers),
		fmt.Sprintf("SECURITY_REQUIRE_SYMBOLS=%t", req.RequireSymbols),
		fmt.Sprintf("SECURITY_SESSION_TIMEOUT=%d", req.SessionTimeout),
		fmt.Sprintf("SECURITY_TWO_FACTOR_AUTH=%t", req.TwoFactorAuth),
	}

	content := strings.Join(lines, "\n")
	if err := os.WriteFile(envPath, []byte(content), 0644); err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   "Failed to save config: " + err.Error(),
		})
		return
	}

	updateEnvFileSecurity(envPath, req)

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"message": "Security configuration saved successfully",
	})
}

func updateEnvFileSecurity(_ string, req SecurityConfigRequest) {
	envFile := ".env"
	if _, err := os.Stat(envFile); os.IsNotExist(err) {
		return
	}

	data, err := os.ReadFile(envFile)
	if err != nil {
		return
	}

	content := string(data)
	content = updateEnvValue(content, "SECURITY_LOGIN_ATTEMPTS", fmt.Sprintf("%d", req.LoginAttempts))
	content = updateEnvValue(content, "SECURITY_LOCKOUT_DURATION", fmt.Sprintf("%d", req.LockoutDuration))
	content = updateEnvValue(content, "SECURITY_MIN_PASSWORD_LENGTH", fmt.Sprintf("%d", req.MinPasswordLength))
	content = updateEnvValue(content, "SECURITY_REQUIRE_UPPERCASE", fmt.Sprintf("%t", req.RequireUppercase))
	content = updateEnvValue(content, "SECURITY_REQUIRE_LOWERCASE", fmt.Sprintf("%t", req.RequireLowercase))
	content = updateEnvValue(content, "SECURITY_REQUIRE_NUMBERS", fmt.Sprintf("%t", req.RequireNumbers))
	content = updateEnvValue(content, "SECURITY_REQUIRE_SYMBOLS", fmt.Sprintf("%t", req.RequireSymbols))
	content = updateEnvValue(content, "SECURITY_SESSION_TIMEOUT", fmt.Sprintf("%d", req.SessionTimeout))
	content = updateEnvValue(content, "SECURITY_TWO_FACTOR_AUTH", fmt.Sprintf("%t", req.TwoFactorAuth))

	os.WriteFile(envFile, []byte(content), 0644)
}

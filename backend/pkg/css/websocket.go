package css

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/clarkzhu2020/aidecms/config"
	"github.com/clarkzhu2020/aidecms/internal/app/models"
	"github.com/clarkzhu2020/aidecms/pkg/database"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"gorm.io/gorm"
)

// ParseJWTToken 解析JWT令牌并获取用户信息
func ParseJWTToken(tokenString string) (uint, *models.User, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.JWT.SecretKey), nil
	})
	if err != nil {
		return 0, nil, err
	}
	if !token.Valid {
		return 0, nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, nil, errors.New("invalid claims")
	}

	userID, ok := claims["user_id"].(float64)
	if !ok {
		return 0, nil, errors.New("invalid user_id")
	}

	db := database.GetDB()
	var user models.User
	if err := db.First(&user, uint(userID)).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, nil, errors.New("user not found")
		}
		return 0, nil, err
	}

	return uint(userID), &user, nil
}

// WebSocketMessage WebSocket消息
type WebSocketMessage struct {
	Type    string      `json:"type"`
	Data    interface{} `json:"data"`
	From    string      `json:"from,omitempty"`
	Content string      `json:"content,omitempty"` // 支持前端直接发送的content字段
}

// WSClient WebSocket客户端
type WSClient struct {
	ID         string
	UserID     uint
	Username   string
	Avatar     string
	SessionID  string
	Channel    string
	Send       chan WebSocketMessage
	Engine     *CSSEngine
	Connection *websocket.Conn
	closed     bool
	mu         sync.Mutex
}

// WSManager WebSocket管理器
type WSManager struct {
	clients    map[*WSClient]bool
	register   chan *WSClient
	unregister chan *WSClient
	broadcast  chan WebSocketMessage
	mu         sync.RWMutex
	Engine     *CSSEngine
}

// NewWSManager 创建WebSocket管理器
func NewWSManager(engine *CSSEngine) *WSManager {
	return &WSManager{
		clients:    make(map[*WSClient]bool),
		register:   make(chan *WSClient),
		unregister: make(chan *WSClient),
		broadcast:  make(chan WebSocketMessage, 256),
		Engine:     engine,
	}
}

// Start 启动WebSocket管理器
func (m *WSManager) Start(ctx context.Context) {
	hlog.Info("[WS] WebSocket manager started")

	for {
		select {
		case <-ctx.Done():
			hlog.Info("[WS] WebSocket manager stopped")
			return
		case client := <-m.register:
			m.registerClient(client)
		case client := <-m.unregister:
			m.unregisterClient(client)
		case message := <-m.broadcast:
			m.broadcastMessage(message)
		}
	}
}

// Register 注册新客户端
func (m *WSManager) Register(ctx context.Context, authHeader string, conn *websocket.Conn, sessionID, channel string) (*WSClient, error) {
	clientID := uuid.New().String()

	client := &WSClient{
		ID:         clientID,
		SessionID:  sessionID,
		Channel:    channel,
		Send:       make(chan WebSocketMessage, 256),
		Engine:     m.Engine,
		Connection: conn,
	}

	// 尝试解析JWT获取用户信息
	if authHeader != "" && len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		tokenString := authHeader[7:]
		userID, user, err := ParseJWTToken(tokenString)
		if err == nil && user != nil {
			client.UserID = userID
			client.Username = user.Username
			client.Avatar = user.Avatar
		}
	}

	// 发送到注册通道
	m.register <- client

	// 发送欢迎消息
	m.SendToSession(sessionID, WebSocketMessage{
		Type: "connected",
		Data: map[string]interface{}{
			"session_id": sessionID,
			"client_id":  clientID,
			"timestamp":  time.Now().Unix(),
		},
	})

	return client, nil
}

// Unregister 注销客户端
func (m *WSManager) Unregister(client *WSClient) {
	client.mu.Lock()
	if client.closed {
		client.mu.Unlock()
		return
	}
	client.closed = true
	client.mu.Unlock()
	m.unregister <- client
}

// SendLoop 发送消息循环
func (m *WSManager) SendLoop(client *WSClient) {
	defer client.Connection.Close()

	for message := range client.Send {
		data, err := json.Marshal(message)
		if err != nil {
			hlog.Errorf("[WS] Failed to marshal message: %v", err)
			continue
		}

		if err := client.Connection.WriteMessage(websocket.TextMessage, data); err != nil {
			hlog.Errorf("[WS] Failed to send message to %s: %v", client.ID, err)
			break
		}
	}
}

// ReceiveLoop 接收消息循环
func (m *WSManager) ReceiveLoop(ctx context.Context, client *WSClient) {
	defer m.Unregister(client)

	for {
		messageType, data, err := client.Connection.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err) {
				hlog.Infof("[WS] Client %s disconnected unexpectedly: %v", client.ID, err)
			} else {
				hlog.Infof("[WS] Client %s disconnected", client.ID)
			}
			break
		}

		if messageType == websocket.TextMessage || messageType == websocket.BinaryMessage {
			hlog.Infof("[WS] Raw message data: %s", string(data))
			var wsMsg WebSocketMessage
			if err := json.Unmarshal(data, &wsMsg); err != nil {
				hlog.Errorf("[WS] Failed to unmarshal message: %v", err)
				continue
			}

			m.handleClientMessage(ctx, client, &wsMsg)
		}
	}
}

// Broadcast 广播消息
func (m *WSManager) Broadcast(message WebSocketMessage) {
	m.broadcast <- message
}

// SendToSession 发送消息到指定会话
func (m *WSManager) SendToSession(sessionID string, message WebSocketMessage) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for client := range m.clients {
		if client.SessionID == sessionID {
			select {
			case client.Send <- message:
			default:
				hlog.Warnf("[WS] Send channel full for client %s", client.ID)
			}
		}
	}
}

// SendToClient 发送消息到指定客户端
func (m *WSManager) SendToClient(clientID string, message WebSocketMessage) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for client := range m.clients {
		if client.ID == clientID {
			select {
			case client.Send <- message:
			default:
				hlog.Warnf("[WS] Send channel full for client %s", client.ID)
			}
			return
		}
	}
}

// registerClient 注册客户端到map
func (m *WSManager) registerClient(client *WSClient) {
	m.mu.Lock()
	m.clients[client] = true
	m.mu.Unlock()
}

// unregisterClient 从map中移除客户端
func (m *WSManager) unregisterClient(client *WSClient) {
	m.mu.Lock()
	delete(m.clients, client)
	m.mu.Unlock()

	// 通知引擎清理会话
	if m.Engine != nil {
		ctx := context.Background()
		if err := m.Engine.CleanupSession(ctx, client.SessionID); err != nil {
			hlog.Errorf("[WS] Failed to cleanup session %s: %v", client.SessionID, err)
		}
	}
}

// broadcastMessage 广播消息到所有客户端
func (m *WSManager) broadcastMessage(message WebSocketMessage) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for client := range m.clients {
		select {
		case client.Send <- message:
		default:
			hlog.Warnf("[WS] Send channel full for client %s", client.ID)
		}
	}
}

// handleClientMessage 处理客户端消息
func (m *WSManager) handleClientMessage(ctx context.Context, client *WSClient, msg *WebSocketMessage) {
	hlog.CtxInfof(ctx, "[WS] Received message type: %s from %s", msg.Type, client.ID)

	switch msg.Type {
	case "message":
		m.handleUserMessage(ctx, client, msg)
	case "feedback":
		m.handleFeedbackMessage(ctx, client, msg)
	case "ping":
		// 心跳响应
		client.Send <- WebSocketMessage{
			Type: "pong",
			Data: map[string]interface{}{
				"timestamp": time.Now().Unix(),
			},
		}
	default:
		hlog.Warnf("[WS] Unknown message type: %s", msg.Type)
	}
}

// handleUserMessage 处理用户消息
func (m *WSManager) handleUserMessage(ctx context.Context, client *WSClient, msg *WebSocketMessage) {
	hlog.CtxInfof(ctx, "[WS] handleUserMessage: Type=%s, Data=%+v, Content=%s", msg.Type, msg.Data, msg.Content)

	var question string

	// 优先从 msg.Content 获取 (前端直接发送: {"type":"message","content":"xxx"})
	if msg.Content != "" {
		question = msg.Content
	}

	// 备选: 从 msg.Data 中查找 question (新格式: {"type":"message","data":{"question":"xxx"}})
	if question == "" && msg.Data != nil {
		if dataMap, ok := msg.Data.(map[string]interface{}); ok {
			if q, ok := dataMap["question"].(string); ok && q != "" {
				question = q
			}
		}
	}

	// 备选: 从 msg.Data 中查找 content (旧格式: {"type":"message","data":"xxx"})
	if question == "" && msg.Data != nil {
		if content, ok := msg.Data.(string); ok && content != "" {
			question = content
		}
	}

	if question == "" {
		hlog.CtxErrorf(ctx, "[WS] question not found in message")
		m.SendToSession(client.SessionID, WebSocketMessage{
			Type: "error",
			From: "system",
			Data: map[string]interface{}{
				"error": "Question is required",
			},
		})
		return
	}

	hlog.CtxInfof(ctx, "[WS] Processing question: %s", question)

	// 发送typing消息
	m.SendToSession(client.SessionID, WebSocketMessage{
		Type: "typing",
		From: "assistant",
	})

	// 处理问题
	if m.Engine != nil {
		answer, err := m.Engine.ProcessQuestion(ctx, client.SessionID, question)
		if err != nil {
			m.SendToSession(client.SessionID, WebSocketMessage{
				Type: "error",
				From: "system",
				Data: map[string]interface{}{
					"error": err.Error(),
				},
			})
			return
		}

		// 发送响应
		response := WebSocketMessage{
			Type: "message",
			From: "assistant",
			Data: map[string]interface{}{
				"content":     answer.Content,
				"confidence":  answer.Confidence,
				"sources":     answer.Sources,
				"actions":     answer.SuggestedActions,
				"transfer_to": answer.TransferTo,
				"timestamp":   time.Now().Unix(),
			},
		}

		m.SendToSession(client.SessionID, response)

		// 停止typing
		m.SendToSession(client.SessionID, WebSocketMessage{
			Type: "stop_typing",
			From: "assistant",
		})
	}
}

// handleFeedbackMessage 处理反馈消息
func (m *WSManager) handleFeedbackMessage(ctx context.Context, client *WSClient, msg *WebSocketMessage) {
	// TODO: 保存反馈到数据库
	hlog.CtxInfof(ctx, "[WS] User feedback received: %+v", msg.Data)
}

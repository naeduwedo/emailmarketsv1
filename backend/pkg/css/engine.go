package css

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/clarkzhu2020/aidecms/pkg/css/conversation"
	"github.com/clarkzhu2020/aidecms/pkg/css/kb"
	"github.com/clarkzhu2020/aidecms/pkg/css/rag"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/cloudwego/hertz/pkg/common/hlog"
)

type ChatModel interface {
	Generate(ctx context.Context, messages []*schema.Message, opts ...model.Option) (*schema.Message, error)
}

type CSSEngine struct {
	chatModel    ChatModel
	ragRetriever *rag.Retriever
	kbService    *kb.Service
	convManager  *conversation.Manager
	config       *Config
}

type Config struct {
	DefaultModel            string
	Temperature             float64
	MaxTokens               int
	TopK                    int
	ConfidenceThreshold     float64
	TransferOnLowConfidence bool
	MaxRetries              int
	TransferKeywords        []string
	SessionTimeout          time.Duration
	MaxHistory              int
}

func NewCSSEngine(chatModel ChatModel, ragRetriever *rag.Retriever, kbService *kb.Service, convMgr *conversation.Manager, config *Config) *CSSEngine {
	return &CSSEngine{
		chatModel:    chatModel,
		ragRetriever: ragRetriever,
		kbService:    kbService,
		convManager:  convMgr,
		config:       config,
	}
}

type Answer struct {
	Content          string      `json:"content"`
	Confidence       float64     `json:"confidence"`
	Sources          []SourceRef `json:"sources"`
	SuggestedActions []string    `json:"suggested_actions,omitempty"`
	TransferTo       *string     `json:"transfer_to,omitempty"`
}

type SourceRef struct {
	DocumentID string  `json:"document_id"`
	Title      string  `json:"title"`
	Relevance  float64 `json:"relevance"`
	Snippet    string  `json:"snippet"`
}

func (e *CSSEngine) ProcessQuestion(ctx context.Context, sessionID, question string) (*Answer, error) {
	hlog.CtxInfof(ctx, "[CSS] Processing question for session %s: %s", sessionID, question)

	session, err := e.convManager.GetOrCreateSession(ctx, sessionID)
	if err != nil {
		hlog.CtxErrorf(ctx, "[CSS] Failed to get session: %v", err)
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	if err := e.convManager.SaveMessage(ctx, sessionID, "user", question); err != nil {
		hlog.CtxErrorf(ctx, "[CSS] Failed to save user message: %v", err)
	}

	var docs []rag.Document
	if e.ragRetriever != nil {
		docs, err = e.ragRetriever.Search(ctx, question, e.config.TopK)
		if err != nil {
			hlog.CtxErrorf(ctx, "[CSS] RAG search failed: %v", err)
			docs = nil
		}
	} else {
		hlog.CtxWarnf(ctx, "[CSS] RAG retriever not available, skipping knowledge base search")
	}

	history, err := e.convManager.GetHistory(ctx, sessionID, e.config.MaxHistory)
	if err != nil {
		hlog.CtxErrorf(ctx, "[CSS] Failed to get history: %v", err)
		history = nil
	}

	prompt := e.buildPrompt(question, docs, history)

	aiAnswer, err := e.callAI(ctx, prompt)
	if err != nil {
		hlog.CtxErrorf(ctx, "[CSS] AI generation failed: %v", err)

		if e.config.TransferOnLowConfidence {
			transferErr := e.transferToHuman(ctx, session, "ai_failed", "AI服务暂时不可用，已为您转接人工客服")
			if transferErr != nil {
				hlog.CtxErrorf(ctx, "[CSS] Transfer to human failed: %v", transferErr)
			}
			return &Answer{
				Content:    "AI服务暂时不可用，已为您转接人工客服",
				Confidence: 0.0,
				TransferTo: strPtr("agent"),
			}, nil
		}
		return nil, fmt.Errorf("ai generation failed: %w", err)
	}

	confidence := e.evaluateConfidence(question, aiAnswer, docs)

	if e.shouldTransfer(ctx, session, question, confidence) {
		answer := &Answer{
			Content:    "您的问题比较复杂，我正在为您转接人工客服，请稍候...",
			Confidence: confidence,
			TransferTo: strPtr("agent"),
		}

		go func() {
			if err := e.transferToHuman(ctx, session, "low_confidence", question); err != nil {
				hlog.Errorf("[CSS] Transfer to human failed: %v", err)
			}
		}()

		return answer, nil
	}

	sourceRefs := e.buildSourceRefs(docs)
	answer := &Answer{
		Content:          aiAnswer,
		Confidence:       confidence,
		Sources:          sourceRefs,
		SuggestedActions: e.suggestActions(question, aiAnswer, docs),
	}

	if err := e.convManager.SaveMessage(ctx, sessionID, "assistant", aiAnswer); err != nil {
		hlog.CtxErrorf(ctx, "[CSS] Failed to save assistant message: %v", err)
	}

	if err := e.convManager.UpdateSessionActivity(ctx, sessionID); err != nil {
		hlog.CtxErrorf(ctx, "[CSS] Failed to update session activity: %v", err)
	}

	hlog.CtxInfof(ctx, "[CSS] Answer generated with confidence %.2f", confidence)
	return answer, nil
}

func (e *CSSEngine) buildPrompt(question string, docs []rag.Document, history []conversation.Message) string {
	prompt := "你是一个专业的客服助手。请基于以下知识库内容回答用户问题。\n\n"

	if len(docs) > 0 {
		prompt += "知识库内容：\n"
		for i, doc := range docs {
			prompt += fmt.Sprintf("\n【文档%d】%s\n内容：%s\n", i+1, doc.Title, doc.Content)
		}
		prompt += "\n"
	}

	if len(history) > 0 {
		prompt += "对话历史：\n"
		for _, msg := range history {
			role := "用户"
			if msg.Role == "assistant" {
				role = "客服"
			}
			prompt += fmt.Sprintf("%s：%s\n", role, msg.Content)
		}
		prompt += "\n"
	}

	prompt += fmt.Sprintf("用户问题：%s\n\n", question)
	prompt += "请基于知识库提供准确、专业的回答。如果知识库中没有相关信息，请诚实告知用户。"

	return prompt
}

func (e *CSSEngine) callAI(ctx context.Context, prompt string) (string, error) {
	if e.chatModel == nil {
		return "", fmt.Errorf("chat model not initialized")
	}

	systemMsg := &schema.Message{
		Role:    schema.System,
		Content: "你是一个专业的客服助手，善于基于知识库回答用户问题，语言友好、专业。",
	}
	userMsg := &schema.Message{
		Role:    schema.User,
		Content: prompt,
	}

	resp, err := e.chatModel.Generate(ctx, []*schema.Message{systemMsg, userMsg})
	if err != nil {
		return "", err
	}

	return resp.Content, nil
}

func (e *CSSEngine) evaluateConfidence(question string, answer string, docs []rag.Document) float64 {
	confidence := 0.75

	if len(docs) > 0 {
		confidence += 0.15
	}

	if len(answer) < 50 {
		confidence -= 0.1
	} else if len(answer) > 500 {
		confidence += 0.05
	}

	uncertainPhrases := []string{"可能", "也许", "不确定", "需要确认", "不清楚"}
	for _, phrase := range uncertainPhrases {
		if containsString(answer, phrase) {
			confidence -= 0.15
			break
		}
	}

	if confidence > 1.0 {
		confidence = 1.0
	} else if confidence < 0.0 {
		confidence = 0.0
	}

	return confidence
}

func (e *CSSEngine) shouldTransfer(ctx context.Context, session *conversation.Session, question string, confidence float64) bool {
	if e.config.TransferOnLowConfidence && confidence < e.config.ConfidenceThreshold {
		hlog.CtxInfof(ctx, "[CSS] Low confidence (%.2f < %.2f), transferring to human", confidence, e.config.ConfidenceThreshold)
		return true
	}

	for _, keyword := range e.config.TransferKeywords {
		if containsString(question, keyword) {
			hlog.CtxInfof(ctx, "[CSS] Transfer keyword detected: %s", keyword)
			return true
		}
	}

	if containsString(question, "人工") || containsString(question, "客服") || containsString(question, "转接") {
		hlog.CtxInfof(ctx, "[CSS] User requested human agent")
		return true
	}

	return false
}

func (e *CSSEngine) transferToHuman(ctx context.Context, session *conversation.Session, reason, userMessage string) error {
	hlog.CtxInfof(ctx, "[CSS] Transferring session %s to human (reason: %s)", session.ID, reason)

	if err := e.convManager.UpdateSessionStatus(ctx, session.ID, "transferred", nil); err != nil {
		return fmt.Errorf("failed to update session status: %w", err)
	}

	agentID := e.findAvailableAgent()
	if agentID != nil {
		if err := e.convManager.AssignSessionToAgent(ctx, session.ID, *agentID); err != nil {
			return fmt.Errorf("failed to assign session to agent: %w", err)
		}
	}

	if err := e.convManager.SaveTransferRecord(ctx, session.ID, "ai", "", "agent", fmt.Sprintf("%v", agentID), reason, userMessage); err != nil {
		hlog.CtxErrorf(ctx, "[CSS] Failed to save transfer record: %v", err)
	}

	return nil
}

func (e *CSSEngine) findAvailableAgent() *uint64 {
	return nil
}

func (e *CSSEngine) buildSourceRefs(docs []rag.Document) []SourceRef {
	if len(docs) == 0 {
		return []SourceRef{}
	}

	refs := make([]SourceRef, len(docs))
	for i, doc := range docs {
		snippet := doc.Content
		if len(snippet) > 200 {
			snippet = snippet[:200] + "..."
		}

		refs[i] = SourceRef{
			DocumentID: doc.ID,
			Title:      doc.Title,
			Relevance:  doc.Relevance,
			Snippet:    snippet,
		}
	}
	return refs
}

func (e *CSSEngine) suggestActions(question string, answer string, docs []rag.Document) []string {
	actions := []string{}

	if containsString(question, "退款") {
		actions = append(actions, "查看退款政策")
		actions = append(actions, "发起退款申请")
	} else if containsString(question, "价格") {
		actions = append(actions, "查看价格表")
		actions = append(actions, "联系销售顾问")
	} else if containsString(question, "投诉") {
		actions = append(actions, "提交投诉单")
		actions = append(actions, "拨打投诉热线")
	} else if containsString(answer, "建议联系客服") {
		actions = append(actions, "转接人工客服")
	}

	return actions
}

func (e *CSSEngine) GetEngineStats() map[string]interface{} {
	stats := map[string]interface{}{
		"config":        e.config,
		"ai_model":      e.config.DefaultModel,
		"rag_enabled":   e.ragRetriever != nil,
		"session_count": e.convManager.GetSessionCount(),
	}

	if e.kbService != nil {
		ctx := context.Background()
		docCount, _ := e.kbService.GetDocumentCount(ctx)
		stats["document_count"] = docCount
	}

	return stats
}

func (e *CSSEngine) CreateDocument(ctx context.Context, doc *kb.Document) error {
	if e.kbService == nil {
		return fmt.Errorf("knowledge base service not initialized")
	}
	return e.kbService.CreateDocument(ctx, doc)
}

func (e *CSSEngine) GetDocument(ctx context.Context, id string) (*kb.Document, error) {
	if e.kbService == nil {
		return nil, fmt.Errorf("knowledge base service not initialized")
	}
	return e.kbService.GetDocumentByID(ctx, id)
}

func (e *CSSEngine) ListDocuments(ctx context.Context, category, status string, page, pageSize int) ([]kb.Document, int64, error) {
	if e.kbService == nil {
		return nil, 0, fmt.Errorf("knowledge base service not initialized")
	}
	return e.kbService.GetDocuments(ctx, category, status, page, pageSize)
}

func (e *CSSEngine) UpdateDocument(ctx context.Context, id string, updates map[string]interface{}) error {
	if e.kbService == nil {
		return fmt.Errorf("knowledge base service not initialized")
	}
	return e.kbService.UpdateDocument(ctx, id, updates)
}

func (e *CSSEngine) DeleteDocument(ctx context.Context, id string) error {
	if e.kbService == nil {
		return fmt.Errorf("knowledge base service not initialized")
	}
	return e.kbService.DeleteDocument(ctx, id)
}

func (e *CSSEngine) IndexDocument(ctx context.Context, id string) error {
	if e.kbService == nil {
		return fmt.Errorf("knowledge base service not initialized")
	}
	doc, err := e.kbService.GetDocumentByID(ctx, id)
	if err != nil {
		return err
	}
	if doc == nil {
		return fmt.Errorf("document not found")
	}

	if e.ragRetriever == nil {
		return fmt.Errorf("RAG retriever not initialized")
	}

	_, err = e.ragRetriever.IndexDocument(ctx, doc)
	if err != nil {
		e.kbService.UpdateDocumentStatus(ctx, id, "failed")
		return err
	}

	return e.kbService.UpdateDocumentStatus(ctx, id, "indexed")
}

func (e *CSSEngine) IndexAllDocuments(ctx context.Context) (int, error) {
	if e.kbService == nil {
		return 0, fmt.Errorf("knowledge base service not initialized")
	}
	if e.ragRetriever == nil {
		return 0, fmt.Errorf("RAG retriever not initialized")
	}

	docs, _, err := e.kbService.GetDocuments(ctx, "", "processing", 1, 1000)
	if err != nil {
		return 0, err
	}

	indexed := 0
	for _, doc := range docs {
		if err := e.IndexDocument(ctx, doc.ID); err != nil {
			hlog.CtxErrorf(ctx, "[Engine] Failed to index document %s: %v", doc.ID, err)
			continue
		}
		indexed++
	}

	return indexed, nil
}

func (e *CSSEngine) SearchKB(ctx context.Context, query string, topK int) ([]rag.Document, error) {
	if e.ragRetriever == nil {
		return nil, fmt.Errorf("RAG retriever not initialized")
	}
	return e.ragRetriever.Search(ctx, query, topK)
}

func (e *CSSEngine) AskWithKB(ctx context.Context, question string, topK int) (string, []rag.Document, error) {
	docs, err := e.SearchKB(ctx, question, topK)
	if err != nil {
		return "", nil, err
	}

	if len(docs) == 0 {
		return "抱歉，知识库中没有找到相关信息。", nil, nil
	}

	contextStr := buildContextFromDocs(docs)
	prompt := fmt.Sprintf("基于以下知识库内容回答用户问题。如果知识库中没有相关信息，请说明无法回答。\n\n知识库内容：\n%s\n\n用户问题：%s", contextStr, question)

	answer, err := e.callAI(ctx, prompt)
	if err != nil {
		return "", docs, fmt.Errorf("AI回答失败: %w", err)
	}

	return answer, docs, nil
}

func buildContextFromDocs(docs []rag.Document) string {
	if len(docs) == 0 {
		return ""
	}
	var sb strings.Builder
	for i, doc := range docs {
		sb.WriteString(fmt.Sprintf("【文档%d】%s\n%s\n\n", i+1, doc.Title, doc.Content))
	}
	return sb.String()
}

func (e *CSSEngine) GetConversationHistory(ctx context.Context, sessionID string, limit int) ([]map[string]interface{}, error) {
	if e.convManager == nil {
		return nil, fmt.Errorf("conversation manager not initialized")
	}

	messages, err := e.convManager.GetHistory(ctx, sessionID, limit)
	if err != nil {
		return nil, err
	}

	result := make([]map[string]interface{}, len(messages))
	for i, msg := range messages {
		result[i] = map[string]interface{}{
			"id":         msg.ID,
			"role":       msg.Role,
			"content":    msg.Content,
			"created_at": msg.CreatedAt.Format("2006-01-02 15:04:05"),
		}
	}

	return result, nil
}

func (e *CSSEngine) GetStats(ctx context.Context) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	if e.convManager != nil {
		sessionStats, _ := e.convManager.GetSessionStats(ctx)
		agentStats, _ := e.convManager.GetAgentStats(ctx)
		todayStats, _ := e.convManager.GetTodayStats(ctx)

		for k, v := range sessionStats {
			stats[k] = v
		}
		for k, v := range agentStats {
			stats[k] = v
		}
		for k, v := range todayStats {
			stats[k] = v
		}
	}

	if e.kbService != nil {
		docCount, _ := e.kbService.GetDocumentCount(ctx)
		stats["total_documents"] = docCount
	}

	if e.ragRetriever != nil {
		ragStats, _ := e.ragRetriever.GetRetrieverStats(ctx)
		for k, v := range ragStats {
			stats[k] = v
		}
	}

	return stats, nil
}

// CleanupSession 清理会话相关资源（WebSocket断开时调用）
func (e *CSSEngine) CleanupSession(ctx context.Context, sessionID string) error {
	if e.convManager == nil {
		return nil
	}

	hlog.CtxInfof(ctx, "[Engine] Cleaning up session: %s", sessionID)

	// 更新会话状态为关闭
	if err := e.convManager.CloseSession(ctx, sessionID); err != nil {
		hlog.CtxErrorf(ctx, "[Engine] Failed to close session %s: %v", sessionID, err)
		return err
	}

	hlog.CtxInfof(ctx, "[Engine] Session %s cleaned up successfully", sessionID)
	return nil
}

func containsString(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		len(s) > len(substr) && (s[:len(substr)] == substr ||
			s[len(s)-len(substr):] == substr ||
			containsSubstring(s, substr)))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func strPtr(s string) *string {
	return &s
}

package css

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/clarkzhu2020/aidecms/pkg/css/conversation"
	"github.com/clarkzhu2020/aidecms/pkg/css/kb"
	"github.com/clarkzhu2020/aidecms/pkg/css/rag"
	"github.com/cloudwego/eino-ext/components/model/ollama"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"gorm.io/gorm"
)

var cssEnvCache = make(map[string]string)

func loadCSSEnvFile() {
	cssEnvCache = make(map[string]string)
	envPath := filepath.Join("cfg", "css.env")
	data, err := os.ReadFile(envPath)
	if err != nil {
		return
	}
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
				value = value[1 : len(value)-1]
			}
			cssEnvCache[key] = value
		}
	}
}

func loadAIEnvFile() map[string]string {
	aiEnvCache := make(map[string]string)
	envPath := filepath.Join("cfg", "ai.env")
	data, err := os.ReadFile(envPath)
	if err != nil {
		return aiEnvCache
	}
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
				value = value[1 : len(value)-1]
			}
			aiEnvCache[key] = value
		}
	}
	return aiEnvCache
}

func getAIConfig(key, defaultValue string) string {
	aiEnvCache := loadAIEnvFile()
	if value, ok := aiEnvCache[key]; ok && value != "" {
		return value
	}
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

type OllamaChatModel struct {
	model *ollama.ChatModel
}

func (o *OllamaChatModel) Generate(ctx context.Context, messages []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	return o.model.Generate(ctx, messages, opts...)
}

func InitCustomerServiceSystem(db *gorm.DB, aiManager interface{}) (*CSSEngine, *WSManager) {
	config := loadConfig()

	hlog.Infof("[CSS] Initializing customer service system...")
	hlog.Infof("[CSS] Config: model=%s, top_k=%d, confidence=%.2f",
		config.DefaultModel, config.TopK, config.ConfidenceThreshold)

	// 自动迁移CSS相关数据库表（已通过SQL文件初始化，跳过AutoMigrate以避免PostgreSQL类型兼容问题）
	// hlog.Infof("[CSS] Migrating database tables...")
	// if err := db.AutoMigrate(
	// 	// conversation包的表（用于运行时会话管理）
	// 	&conversation.Session{},
	// 	&conversation.Message{},
	// 	// models包的表（用于持久化存储）
	// 	&models.CSSSession{},
	// 	&models.CSSMessage{},
	// 	&models.KBDocument{},
	// 	&models.KBChunk{},
	// 	&models.CSAgent{},
	// 	&models.CSTransfer{},
	// 	&models.CSSFeedback{},
	// ); err != nil {
	// 	hlog.Errorf("[CSS] Failed to migrate database tables: %v", err)
	// } else {
	// 	hlog.Infof("[CSS] Database tables migrated successfully")
	// }

	convManager := conversation.NewManager(db)
	hlog.Infof("[CSS] Conversation manager initialized")

	ollamaBaseURL := getAIConfig("OLLAMA_API_BASE", "http://host.docker.internal:11434")
	ollamaModel := getAIConfig("OLLAMA_MODEL", "minimax-m2.7:cloud")
	embedderModel := getAIConfig("OLLAMA_EMBED_MODEL", "nomic-embed-text")

	ctx := context.Background()

	var chatModel *ollama.ChatModel
	var err error

	hlog.Infof("[CSS] Initializing Ollama chat model: baseURL=%s, model=%s", ollamaBaseURL, ollamaModel)
	chatModel, err = ollama.NewChatModel(ctx, &ollama.ChatModelConfig{
		BaseURL: ollamaBaseURL,
		Model:   ollamaModel,
	})
	if err != nil {
		hlog.Warnf("[CSS] Failed to create Ollama chat model: %v (AI chat will be disabled)", err)
		chatModel = nil
	} else {
		hlog.Infof("[CSS] Ollama chat model initialized successfully: %s", ollamaModel)
	}

	kbService := kb.NewService(db)
	hlog.Infof("[CSS] Knowledge base service initialized")

	var ragRetriever *rag.Retriever
	embedder, err := rag.NewEmbedder(ctx, ollamaBaseURL, embedderModel)
	if err != nil {
		hlog.Warnf("[CSS] Failed to create RAG embedder: %v (RAG disabled)", err)
	} else {
		hlog.Infof("[CSS] RAG embedder initialized: %s", embedderModel)
		ragRetriever, err = rag.NewRetriever(ctx, db, embedder, kbService)
		if err != nil {
			hlog.Warnf("[CSS] Failed to create RAG retriever: %v", err)
		} else {
			hlog.Infof("[CSS] RAG retriever initialized")
		}
	}

	engine := NewCSSEngine(chatModel, ragRetriever, kbService, convManager, config)
	hlog.Infof("[CSS] Core engine initialized")

	wsManager := NewWSManager(engine)
	go wsManager.Start(context.Background())
	hlog.Infof("[CSS] WebSocket manager started")

	hlog.Infof("[CSS] Customer service system initialized successfully")

	return engine, wsManager
}

func getConfig(key, defaultValue string) string {
	if value, ok := cssEnvCache[key]; ok && value != "" {
		return value
	}
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getConfigInt(key string, defaultValue int) int {
	if value, ok := cssEnvCache[key]; ok && value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getConfigFloat(key string, defaultValue float64) float64 {
	if value, ok := cssEnvCache[key]; ok && value != "" {
		if floatVal, err := strconv.ParseFloat(value, 64); err == nil {
			return floatVal
		}
	}
	if value := os.Getenv(key); value != "" {
		if floatVal, err := strconv.ParseFloat(value, 64); err == nil {
			return floatVal
		}
	}
	return defaultValue
}

func getConfigBool(key string, defaultValue bool) bool {
	if value, ok := cssEnvCache[key]; ok && value != "" {
		if boolVal, err := strconv.ParseBool(value); err == nil {
			return boolVal
		}
	}
	if value := os.Getenv(key); value != "" {
		if boolVal, err := strconv.ParseBool(value); err == nil {
			return boolVal
		}
	}
	return defaultValue
}

func getConfigList(key string, defaultValue []string) []string {
	if value, ok := cssEnvCache[key]; ok && value != "" {
		return strings.Split(value, ",")
	}
	if value := os.Getenv(key); value != "" {
		return strings.Split(value, ",")
	}
	return defaultValue
}

func loadConfig() *Config {
	loadCSSEnvFile()
	return &Config{
		DefaultModel:            getConfig("CSS_DEFAULT_MODEL", "ollama"),
		Temperature:             getConfigFloat("CSS_TEMPERATURE", 0.7),
		MaxTokens:               getConfigInt("CSS_MAX_TOKENS", 1000),
		TopK:                    getConfigInt("CSS_TOP_K", 5),
		ConfidenceThreshold:     getConfigFloat("CSS_CONFIDENCE_THRESHOLD", 0.6),
		TransferOnLowConfidence: getConfigBool("CSS_TRANSFER_ON_LOW_CONFIDENCE", true),
		MaxRetries:              getConfigInt("CSS_MAX_RETRIES", 3),
		TransferKeywords:        getConfigList("CSS_TRANSFER_KEYWORDS", []string{"投诉", "退款", "人工", "转接"}),
		SessionTimeout:          time.Duration(getConfigInt("CSS_SESSION_TIMEOUT", 1800)) * time.Second,
		MaxHistory:              getConfigInt("CSS_MAX_HISTORY", 10),
	}
}

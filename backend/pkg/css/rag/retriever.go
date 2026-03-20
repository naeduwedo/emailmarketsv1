package rag

import (
	"context"
	"fmt"

	"github.com/clarkzhu2020/aidecms/pkg/css/kb"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"gorm.io/gorm"
)

// Retriever RAG检索器
type Retriever struct {
	db          *gorm.DB
	embedder    *Embedder
	vectorStore *VectorStore
	kbService   *kb.Service
}

// NewRetriever 创建RAG检索器
func NewRetriever(ctx context.Context, db *gorm.DB, embedder *Embedder, kbService *kb.Service) (*Retriever, error) {
	vectorStore, err := NewVectorStore(db)
	if err != nil {
		return nil, fmt.Errorf("failed to create vector store: %w", err)
	}

	return &Retriever{
		db:          db,
		embedder:    embedder,
		vectorStore: vectorStore,
		kbService:   kbService,
	}, nil
}

// Document 文档
type Document struct {
	ID        string
	Title     string
	Content   string
	Relevance float64
}

// SearchResult 搜索结果
type SearchResult struct {
	DocumentID string
	Title      string
	Content    string
	Score      float64
	Metadata   map[string]interface{}
}

// Search 执行RAG检索
func (r *Retriever) Search(ctx context.Context, query string, topK int) ([]Document, error) {
	hlog.CtxInfof(ctx, "[RAG] Searching for: %s (topK=%d)", query, topK)

	if r == nil {
		hlog.CtxErrorf(ctx, "[RAG] Retriever is nil")
		return nil, fmt.Errorf("retriever is nil")
	}

	// 1. 将查询向量化
	if r.embedder == nil {
		hlog.CtxErrorf(ctx, "[RAG] Embedder is nil")
		return nil, fmt.Errorf("embedder is nil")
	}
	queryVector, err := r.embedder.Embed(ctx, query)
	if err != nil {
		hlog.CtxErrorf(ctx, "[RAG] Failed to embed query: %v", err)
		return nil, err
	}

	// 2. 向量相似度检索
	if r.vectorStore == nil {
		hlog.CtxErrorf(ctx, "[RAG] VectorStore is nil")
		return []Document{}, nil // Return empty instead of error
	}
	vectorResults, err := r.vectorStore.Search(ctx, queryVector, topK)
	if err != nil {
		hlog.CtxErrorf(ctx, "[RAG] Vector search failed: %v", err)
		// Return empty docs instead of error
		return []Document{}, nil
	}

	// 3. 关键词全文检索（混合检索）
	var keywordResults []SearchResult
	if r.kbService != nil {
		kbResults, err := r.kbService.FullTextSearch(ctx, query, topK)
		if err != nil {
			hlog.CtxErrorf(ctx, "[RAG] Full-text search failed: %v", err)
		} else {
			keywordResults = r.convertKbResults(kbResults)
		}
	}

	// 4. 结果融合和重排序
	docs := r.mergeResults(vectorResults, keywordResults, topK)

	hlog.CtxInfof(ctx, "[RAG] Found %d documents", len(docs))
	return docs, nil
}

// mergeResults 融合向量检索和关键词检索结果
func (r *Retriever) mergeResults(vectorResults []VectorSearchResult, keywordResults []SearchResult, topK int) []Document {
	// 将 VectorSearchResult 转换为 SearchResult 格式用于合并
	convertedVectorResults := make([]SearchResult, len(vectorResults))
	for i, v := range vectorResults {
		convertedVectorResults[i] = SearchResult{
			DocumentID: v.DocumentID,
			Score:      v.Score,
		}
	}
	return r.mergeSearchResults(convertedVectorResults, keywordResults, topK)
}

// mergeSearchResults 融合两个搜索结果
func (r *Retriever) mergeSearchResults(vectorResults, keywordResults []SearchResult, topK int) []Document {
	// 创建评分map，避免重复
	scores := make(map[string]float64)

	// 向量检索结果权重: 0.7
	for _, result := range vectorResults {
		scores[result.DocumentID] = result.Score * 0.7
	}

	// 关键词检索结果权重: 0.3
	for _, result := range keywordResults {
		if existingScore, exists := scores[result.DocumentID]; exists {
			scores[result.DocumentID] = existingScore + result.Score*0.3
		} else {
			scores[result.DocumentID] = result.Score * 0.3
		}
	}

	// 获取完整文档内容
	docs := make([]Document, 0, topK)
	for docID, score := range scores {
		doc, err := r.kbService.GetDocumentByID(context.Background(), docID)
		if err != nil {
			continue
		}

		docs = append(docs, Document{
			ID:        docID,
			Title:     doc.Title,
			Content:   doc.Content,
			Relevance: score,
		})

		if len(docs) >= topK {
			break
		}
	}

	// 按相关性排序
	sortDocumentsByRelevance(docs)

	return docs
}

// sortDocumentsByRelevance 按相关性排序
func sortDocumentsByRelevance(docs []Document) {
	n := len(docs)
	for i := 0; i < n-1; i++ {
		for j := 0; j < n-i-1; j++ {
			if docs[j].Relevance < docs[j+1].Relevance {
				docs[j], docs[j+1] = docs[j+1], docs[j]
			}
		}
	}
}

// convertKbResults 转换 kb.SearchResult 到 rag.SearchResult
func (r *Retriever) convertKbResults(kbResults []kb.SearchResult) []SearchResult {
	results := make([]SearchResult, len(kbResults))
	for i, kbResult := range kbResults {
		results[i] = SearchResult{
			DocumentID: kbResult.DocumentID,
			Title:      kbResult.Title,
			Content:    kbResult.Content,
			Score:      kbResult.Score,
		}
	}
	return results
}

// GetRetrieverStats 获取检索器统计信息
func (r *Retriever) GetRetrieverStats(ctx context.Context) (map[string]interface{}, error) {
	docCount, err := r.kbService.GetDocumentCount(ctx)
	if err != nil {
		return nil, err
	}

	chunkCount, err := r.vectorStore.GetChunkCount(ctx)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_documents":         docCount,
		"total_chunks":            chunkCount,
		"vector_search_enabled":   r.vectorStore != nil,
		"fulltext_search_enabled": true,
	}, nil
}

func (r *Retriever) IndexDocument(ctx context.Context, doc *kb.Document) ([]Document, error) {
	if r.embedder == nil {
		return nil, fmt.Errorf("embedder not initialized")
	}

	chunks := chunkText(doc.Content, 500)

	for i, chunk := range chunks {
		vector, err := r.embedder.Embed(ctx, chunk)
		if err != nil {
			hlog.CtxErrorf(ctx, "[RAG] Failed to embed chunk %d: %v", i, err)
			continue
		}

		err = r.vectorStore.Store(ctx, doc.ID, chunk, vector, len(chunk)/4, i)
		if err != nil {
			hlog.CtxErrorf(ctx, "[RAG] Failed to store chunk %d: %v", i, err)
			continue
		}

		if err := r.kbService.IncrementChunkCount(ctx, doc.ID); err != nil {
			hlog.CtxErrorf(ctx, "[RAG] Failed to increment chunk count: %v", err)
		}
	}

	hlog.CtxInfof(ctx, "[RAG] Indexed %d chunks for document %s", len(chunks), doc.ID)
	return []Document{}, nil
}

func chunkText(text string, maxTokens int) []string {
	if len(text) == 0 {
		return []string{}
	}

	var chunks []string
	runes := []rune(text)
	start := 0

	for start < len(runes) {
		end := start + maxTokens
		if end > len(runes) {
			end = len(runes)
		}

		if end < len(runes) {
			for end > start && runes[end-1] != ' ' && runes[end-1] != '。' && runes[end-1] != '.' && runes[end-1] != '\n' {
				end--
			}
			if end == start {
				end = start + maxTokens
				if end > len(runes) {
					end = len(runes)
				}
			}
		}

		chunks = append(chunks, string(runes[start:end]))
		start = end
	}

	return chunks
}

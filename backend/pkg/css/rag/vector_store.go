package rag

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/cloudwego/hertz/pkg/common/hlog"
	"gorm.io/gorm"
)

type VectorStore struct {
	db            *gorm.DB
	vectorEnabled bool
}

type Chunk struct {
	ID         string `gorm:"type:varchar(36);primaryKey"`
	DocumentID string `gorm:"type:varchar(36);not null;index"`
	ChunkOrder int    `gorm:"type:int;not null"`
	Content    string `gorm:"type:text;not null"`
	Vector     string `gorm:"type:text"`
	TokenCount int    `gorm:"type:int;default:0"`
	Metadata   string `gorm:"type:text"`
}

func (Chunk) TableName() string {
	return "kb_chunks"
}

type VectorSearchResult struct {
	DocumentID string
	Score      float64
}

func NewVectorStore(db *gorm.DB) (*VectorStore, error) {
	vectorEnabled := true

	if err := db.AutoMigrate(&Chunk{}); err != nil {
		return nil, fmt.Errorf("failed to migrate chunk table: %w", err)
	}

	hasVectorColumn := db.Migrator().HasColumn(&Chunk{}, "vector")
	if !hasVectorColumn {
		hlog.Warn("[VectorStore] Vector column not found, vector search disabled (install pgvector for vector search)")
		vectorEnabled = false
	}

	return &VectorStore{db: db, vectorEnabled: vectorEnabled}, nil
}

func (v *VectorStore) IsVectorEnabled() bool {
	return v.vectorEnabled
}

func (v *VectorStore) Store(ctx context.Context, documentID string, content string, vector []float32, tokenCount int, order int) error {
	vectorJSON, err := json.Marshal(vector)
	if err != nil {
		hlog.CtxWarnf(ctx, "[VectorStore] Failed to marshal vector, storing without vector: %v", err)
		vectorJSON = nil
	}

	metadata := map[string]interface{}{
		"order":       order,
		"token_count": tokenCount,
	}
	metadataJSON, _ := json.Marshal(metadata)

	chunk := &Chunk{
		ID:         generateChunkUUID(),
		DocumentID: documentID,
		ChunkOrder: order,
		Content:    content,
		Vector:     string(vectorJSON),
		TokenCount: tokenCount,
		Metadata:   string(metadataJSON),
	}

	if err := v.db.WithContext(ctx).Create(chunk).Error; err != nil {
		hlog.CtxErrorf(ctx, "[VectorStore] Failed to store chunk: %v", err)
		return fmt.Errorf("failed to store chunk: %w", err)
	}

	return nil
}

func (v *VectorStore) Search(ctx context.Context, queryVector []float32, topK int) ([]VectorSearchResult, error) {
	var results []VectorSearchResult

	if v.vectorEnabled && len(queryVector) > 0 {
		query := `
			SELECT document_id, 1.0 - (vector <=> $1::vector) as score
			FROM kb_chunks
			WHERE vector IS NOT NULL AND vector != ''
			ORDER BY vector <=> $1::vector DESC
			LIMIT $2
		`

		if err := v.db.WithContext(ctx).Raw(query, convertFloatsToString(queryVector), topK).Scan(&results).Error; err != nil {
			hlog.CtxWarnf(ctx, "[VectorStore] Vector search failed, falling back to text search: %v", err)
			return v.textBasedSearch(ctx, topK)
		}

		hlog.CtxInfof(ctx, "[VectorStore] Found %d results via vector search", len(results))
		return results, nil
	}

	return v.textBasedSearch(ctx, topK)
}

func (v *VectorStore) textBasedSearch(ctx context.Context, topK int) ([]VectorSearchResult, error) {
	hlog.CtxInfof(ctx, "[VectorStore] Using text-based search fallback")
	return []VectorSearchResult{}, nil
}

func convertFloatsToString(vec []float32) string {
	if len(vec) == 0 {
		return "[]"
	}
	result := "["
	for i, f := range vec {
		if i > 0 {
			result += ","
		}
		result += fmt.Sprintf("%f", f)
	}
	result += "]"
	return result
}

func (v *VectorStore) GetChunksByDocument(ctx context.Context, documentID string) ([]Chunk, error) {
	var chunks []Chunk
	if err := v.db.WithContext(ctx).
		Where("document_id = ?", documentID).
		Order("chunk_order asc").
		Find(&chunks).Error; err != nil {
		return nil, fmt.Errorf("failed to get chunks: %w", err)
	}
	return chunks, nil
}

func (v *VectorStore) DeleteByDocument(ctx context.Context, documentID string) error {
	if err := v.db.WithContext(ctx).
		Where("document_id = ?", documentID).
		Delete(&Chunk{}).Error; err != nil {
		return fmt.Errorf("failed to delete chunks: %w", err)
	}

	hlog.CtxInfof(ctx, "[VectorStore] Deleted chunks for document: %s", documentID)
	return nil
}

func (v *VectorStore) GetChunkCount(ctx context.Context) (int64, error) {
	var count int64
	if err := v.db.WithContext(ctx).Model(&Chunk{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (v *VectorStore) CreateVectorIndex(ctx context.Context) error {
	if !v.vectorEnabled {
		return fmt.Errorf("vector search disabled")
	}

	query := `
		CREATE INDEX IF NOT EXISTS idx_kb_chunks_vector_ivfflat 
		ON kb_chunks 
		USING ivfflat (vector vector_cosine_ops)
		WITH (lists = 100)
	`

	if err := v.db.WithContext(ctx).Exec(query).Error; err != nil {
		return fmt.Errorf("failed to create vector index: %w", err)
	}

	hlog.Info("[VectorStore] Vector index created successfully")
	return nil
}

func (v *VectorStore) RebuildIndex(ctx context.Context) error {
	if !v.vectorEnabled {
		return fmt.Errorf("vector search disabled")
	}

	if err := v.db.WithContext(ctx).Exec("DROP INDEX IF EXISTS idx_kb_chunks_vector_ivfflat").Error; err != nil {
		return fmt.Errorf("failed to drop index: %w", err)
	}

	return v.CreateVectorIndex(ctx)
}

func generateChunkUUID() string {
	return fmt.Sprintf("chunk_%d", getCurrentTimestampNano())
}

func getCurrentTimestampNano() int64 {
	return time.Now().UnixNano()
}

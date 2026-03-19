package rag

import (
	"context"
	"fmt"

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
	chunk := &Chunk{
		ID:         generateChunkUUID(),
		DocumentID: documentID,
		ChunkOrder: order,
		Content:    content,
		TokenCount: tokenCount,
	}

	if err := v.db.WithContext(ctx).Create(chunk).Error; err != nil {
		hlog.CtxErrorf(ctx, "[VectorStore] Failed to store chunk: %v", err)
		return fmt.Errorf("failed to store chunk: %w", err)
	}

	return nil
}

func (v *VectorStore) Search(ctx context.Context, queryVector []float32, topK int) ([]VectorSearchResult, error) {
	if !v.vectorEnabled {
		hlog.CtxInfof(ctx, "[VectorStore] Vector search disabled, returning empty results")
		return []VectorSearchResult{}, nil
	}

	var results []VectorSearchResult
	query := `
		SELECT document_id, 1.0 - (vector <=> $1) as score
		FROM kb_chunks
		ORDER BY vector <=> $1 DESC
		LIMIT $2
	`

	if err := v.db.WithContext(ctx).Raw(query, queryVector, topK).Scan(&results).Error; err != nil {
		hlog.CtxErrorf(ctx, "[VectorStore] Vector search failed: %v", err)
		return nil, fmt.Errorf("vector search failed: %w", err)
	}

	hlog.CtxInfof(ctx, "[VectorStore] Found %d similar chunks", len(results))
	return results, nil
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
	return int64(1000000000)
}

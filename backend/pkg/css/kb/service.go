package kb

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/cloudwego/hertz/pkg/common/hlog"
	"gorm.io/gorm"
)

// Service 知识库服务
type Service struct {
	db *gorm.DB
}

// Document 文档
type Document struct {
	ID         string `gorm:"type:varchar(36);primaryKey"`
	Title      string `gorm:"type:varchar(255);not null"`
	Category   string `gorm:"type:varchar(100)"`
	Tags       string `gorm:"type:text"`
	Content    string `gorm:"type:text;not null"`
	FileURL    string `gorm:"type:varchar(500)"`
	FileType   string `gorm:"type:varchar(50)"`
	FileSize   int64  `gorm:"type:bigint"`
	ChunkCount int    `gorm:"type:int;default:0"`
	Status     string `gorm:"type:varchar(20);default:'processing'"`
	Version    int    `gorm:"type:int;default:1"`
	CreatedBy  uint64 `gorm:"type:bigint unsigned"`
	CreatedAt  string `gorm:"type:datetime;autoCreateTime"`
	UpdatedAt  string `gorm:"type:datetime;autoUpdateTime"`
}

func (Document) TableName() string {
	return "kb_documents"
}

// SearchResult 搜索结果
type SearchResult struct {
	DocumentID string
	Title      string
	Content    string
	Score      float64
}

// NewService 创建知识库服务
func NewService(db *gorm.DB) *Service {
	// 自动迁移表（如果表不存在或结构变化）
	if err := db.AutoMigrate(&Document{}); err != nil {
		hlog.Errorf("[KB] Failed to migrate documents table: %v", err)
	}

	return &Service{db: db}
}

// CreateDocument 创建文档
func (s *Service) CreateDocument(ctx context.Context, doc *Document) error {
	doc.ID = generateDocUUID()
	doc.CreatedAt = getCurrentTimestamp()
	doc.UpdatedAt = getCurrentTimestamp()

	if err := s.db.WithContext(ctx).Create(doc).Error; err != nil {
		hlog.CtxErrorf(ctx, "[KB] Failed to create document: %v", err)
		return fmt.Errorf("failed to create document: %w", err)
	}

	hlog.CtxInfof(ctx, "[KB] Document created: %s", doc.ID)
	return nil
}

// GetDocumentByID 根据ID获取文档
func (s *Service) GetDocumentByID(ctx context.Context, id string) (*Document, error) {
	doc := &Document{}
	if err := s.db.WithContext(ctx).Where("id = ?", id).First(doc).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get document: %w", err)
	}
	return doc, nil
}

// GetDocuments 获取文档列表
func (s *Service) GetDocuments(ctx context.Context, category, status string, page, pageSize int) ([]Document, int64, error) {
	var docs []Document
	var total int64

	query := s.db.WithContext(ctx).Model(&Document{})

	if category != "" {
		query = query.Where("category = ?", category)
	}

	if status != "" {
		query = query.Where("status = ?", status)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("created_at desc").Find(&docs).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to get documents: %w", err)
	}

	return docs, total, nil
}

// UpdateDocument 更新文档
func (s *Service) UpdateDocument(ctx context.Context, id string, updates map[string]interface{}) error {
	updates["updated_at"] = getCurrentTimestamp()

	if err := s.db.WithContext(ctx).Model(&Document{}).
		Where("id = ?", id).
		Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update document: %w", err)
	}

	hlog.CtxInfof(ctx, "[KB] Document updated: %s", id)
	return nil
}

// DeleteDocument 删除文档
func (s *Service) DeleteDocument(ctx context.Context, id string) error {
	if err := s.db.WithContext(ctx).Where("id = ?", id).Delete(&Document{}).Error; err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}

	hlog.CtxInfof(ctx, "[KB] Document deleted: %s", id)
	return nil
}

// UpdateDocumentStatus 更新文档状态
func (s *Service) UpdateDocumentStatus(ctx context.Context, id, status string) error {
	return s.UpdateDocument(ctx, id, map[string]interface{}{
		"status":     status,
		"updated_at": getCurrentTimestamp(),
	})
}

// IncrementChunkCount 增加分块计数
func (s *Service) IncrementChunkCount(ctx context.Context, id string) error {
	return s.db.WithContext(ctx).Model(&Document{}).
		Where("id = ?", id).
		UpdateColumn("chunk_count", gorm.Expr("chunk_count + 1")).Error
}

// FullTextSearch 全文搜索
func (s *Service) FullTextSearch(ctx context.Context, queryStr string, limit int) ([]SearchResult, error) {
	var results []SearchResult

	query := s.db.WithContext(ctx).Table("kb_documents").
		Select("id, title, content").
		Where("(title LIKE ? OR content LIKE ?)", "%"+queryStr+"%", "%"+queryStr+"%").
		Where("status IN ?", []string{"indexed", "processing"}).
		Order("created_at desc").
		Limit(limit)

	rows, err := query.Rows()
	if err != nil {
		hlog.CtxErrorf(ctx, "[KB] Full-text search failed: %v", err)
		return nil, fmt.Errorf("full-text search failed: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var doc struct {
			ID      string
			Title   string
			Content string
		}
		if err := rows.Scan(&doc.ID, &doc.Title, &doc.Content); err != nil {
			continue
		}

		score := calculateRelevanceScore(doc.Title, doc.Content, queryStr)
		results = append(results, SearchResult{
			DocumentID: doc.ID,
			Title:      doc.Title,
			Content:    doc.Content,
			Score:      score,
		})
	}

	hlog.CtxInfof(ctx, "[KB] Full-text search found %d results for query: %s", len(results), queryStr)
	return results, nil
}

// calculateRelevanceScore 计算相关性分数
func calculateRelevanceScore(title, content, query string) float64 {
	score := 0.0
	titleLower := strings.ToLower(title)
	contentLower := strings.ToLower(content)
	queryLower := strings.ToLower(query)

	if strings.Contains(titleLower, queryLower) {
		score += 0.6
	}
	if strings.Contains(contentLower, queryLower) {
		score += 0.4
	}

	titleWords := strings.Fields(queryLower)
	for _, word := range titleWords {
		if strings.Contains(titleLower, word) {
			score += 0.1
		}
	}

	return score
}

// GetDocumentCount 获取文档总数
func (s *Service) GetDocumentCount(ctx context.Context) (int64, error) {
	var count int64
	if err := s.db.WithContext(ctx).Model(&Document{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

// GetCategories 获取分类列表
func (s *Service) GetCategories(ctx context.Context) ([]string, error) {
	var categories []string
	if err := s.db.WithContext(ctx).Model(&Document{}).
		Where("status = ?", "indexed").
		Distinct("category").
		Pluck("category", &categories).Error; err != nil {
		return nil, err
	}

	// 过滤空值
	filtered := make([]string, 0)
	for _, cat := range categories {
		if cat != "" {
			filtered = append(filtered, cat)
		}
	}

	return filtered, nil
}

// ParseTags 解析标签
func ParseTags(tagsJSON string) []string {
	if tagsJSON == "" {
		return []string{}
	}

	// 简单实现：逗号分隔
	tags := strings.Split(tagsJSON, ",")
	for i, tag := range tags {
		tags[i] = strings.TrimSpace(tag)
	}

	return tags
}

// FormatTags 格式化标签
func FormatTags(tags []string) string {
	return strings.Join(tags, ",")
}

// generateDocUUID 生成文档UUID
func generateDocUUID() string {
	return fmt.Sprintf("doc_%d", getCurrentTimestampNano())
}

func getCurrentTimestamp() string {
	return fmt.Sprintf("%d", getCurrentTimestampNano()/1e9)
}

func getCurrentTimestampNano() int64 {
	return time.Now().UnixNano()
}

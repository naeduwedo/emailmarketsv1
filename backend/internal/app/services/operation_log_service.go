package services

import (
	"context"
	"encoding/json"
	"time"

	"github.com/clarkzhu2020/aidecms/internal/app/models"
	"github.com/clarkzhu2020/aidecms/pkg/database"
	"gorm.io/gorm"
)

// OperationLogService 操作日志服务
type OperationLogService struct {
	db *gorm.DB
}

// NewOperationLogService 创建操作日志服务
func NewOperationLogService() *OperationLogService {
	return &OperationLogService{
		db: database.GetDB(),
	}
}

// LogRequest 日志请求结构
type LogRequest struct {
	UserID       *uint
	Username     string
	Module       string
	Action       string
	ResourceType string
	ResourceID   string
	Description  string
	RequestMethod string
	RequestPath  string
	RequestIP    string
	UserAgent   string
	StatusCode  int
	ErrorMessage string
	OldValue    interface{}
	NewValue    interface{}
	Duration    int
}

// Create 创建操作日志
func (s *OperationLogService) Create(ctx context.Context, req *LogRequest) error {
	log := &models.OperationLog{
		UserID:        req.UserID,
		Username:      req.Username,
		Module:        req.Module,
		Action:        req.Action,
		ResourceType:  req.ResourceType,
		ResourceID:    req.ResourceID,
		Description:   req.Description,
		RequestMethod: req.RequestMethod,
		RequestPath:   req.RequestPath,
		RequestIP:     req.RequestIP,
		UserAgent:     req.UserAgent,
		StatusCode:    req.StatusCode,
		ErrorMessage:  req.ErrorMessage,
		Duration:      req.Duration,
	}

	// 序列化 OldValue 和 NewValue
	if req.OldValue != nil {
		if data, err := json.Marshal(req.OldValue); err == nil {
			log.OldValue = string(data)
		}
	}
	if req.NewValue != nil {
		if data, err := json.Marshal(req.NewValue); err == nil {
			log.NewValue = string(data)
		}
	}

	return s.db.WithContext(ctx).Create(log).Error
}

// List 获取操作日志列表
func (s *OperationLogService) List(ctx context.Context, module, action, username string, startTime, endTime *time.Time, page, pageSize int) ([]models.OperationLog, int64, error) {
	var logs []models.OperationLog
	var total int64

	query := s.db.WithContext(ctx).Model(&models.OperationLog{})

	if module != "" {
		query = query.Where("module = ?", module)
	}
	if action != "" {
		query = query.Where("action = ?", action)
	}
	if username != "" {
		query = query.Where("username LIKE ?", "%"+username+"%")
	}
	if startTime != nil {
		query = query.Where("created_at >= ?", startTime)
	}
	if endTime != nil {
		query = query.Where("created_at <= ?", endTime)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&logs).Error; err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}

// GetByResourceID 根据资源ID获取操作日志
func (s *OperationLogService) GetByResourceID(ctx context.Context, resourceType, resourceID string, page, pageSize int) ([]models.OperationLog, int64, error) {
	var logs []models.OperationLog
	var total int64

	query := s.db.WithContext(ctx).Model(&models.OperationLog{}).
		Where("resource_type = ? AND resource_id = ?", resourceType, resourceID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&logs).Error; err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}

// GetByUserID 根据用户ID获取操作日志
func (s *OperationLogService) GetByUserID(ctx context.Context, userID uint, page, pageSize int) ([]models.OperationLog, int64, error) {
	var logs []models.OperationLog
	var total int64

	query := s.db.WithContext(ctx).Model(&models.OperationLog{}).Where("user_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&logs).Error; err != nil {
		return nil, 0, err
	}

	return logs, total, nil
}

// DeleteOldLogs 删除指定天数之前的日志
func (s *OperationLogService) DeleteOldLogs(ctx context.Context, days int) error {
	before := time.Now().AddDate(0, 0, -days)
	return s.db.WithContext(ctx).Where("created_at < ?", before).Delete(&models.OperationLog{}).Error
}

package services

import (
	"context"
	"errors"
	"time"

	"github.com/clarkzhu2020/aidecms/internal/app/models"
	"github.com/clarkzhu2020/aidecms/pkg/database"
	"gorm.io/gorm"
)

// MailSubscriptionService 邮件订阅服务
type MailSubscriptionService struct {
	db *gorm.DB
}

// NewMailSubscriptionService 创建邮件订阅服务
func NewMailSubscriptionService() *MailSubscriptionService {
	return &MailSubscriptionService{
		db: database.GetDB(),
	}
}

// Subscribe 订阅邮件
func (s *MailSubscriptionService) Subscribe(ctx context.Context, email, source, ipAddress, userAgent string) (*models.MailSubscription, error) {
	// 检查邮箱是否已订阅
	var existing models.MailSubscription
	result := s.db.WithContext(ctx).Where("email = ?", email).First(&existing)
	if result.Error == nil {
		// 已存在，检查状态
		if existing.Status == "unsubscribed" {
			// 重新订阅
			existing.Status = "active"
			existing.Confirmed = false
			existing.UpdatedAt = time.Now()
			if err := s.db.WithContext(ctx).Save(&existing).Error; err != nil {
				return nil, err
			}
			// 记录历史
			s.recordHistory(ctx, existing.ID, "resubscribe", "unsubscribed", "active", ipAddress, userAgent, "")
			return &existing, nil
		}
		// 已订阅且活跃
		return &existing, nil
	}

	if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, result.Error
	}

	// 创建新订阅
	subscription := &models.MailSubscription{
		Email:     email,
		Status:    "active",
		Source:    source,
		Confirmed: false,
		IPAddress: ipAddress,
		UserAgent: userAgent,
	}

	if err := s.db.WithContext(ctx).Create(subscription).Error; err != nil {
		return nil, err
	}

	// 记录历史
	s.recordHistory(ctx, subscription.ID, "subscribe", "", "active", ipAddress, userAgent, "")

	return subscription, nil
}

// Unsubscribe 取消订阅
func (s *MailSubscriptionService) Unsubscribe(ctx context.Context, email, reason string) error {
	var subscription models.MailSubscription
	if err := s.db.WithContext(ctx).Where("email = ?", email).First(&subscription).Error; err != nil {
		return err
	}

	oldStatus := subscription.Status
	subscription.Status = "unsubscribed"
	subscription.UpdatedAt = time.Now()

	if err := s.db.WithContext(ctx).Save(&subscription).Error; err != nil {
		return err
	}

	// 记录历史
	s.recordHistory(ctx, subscription.ID, "unsubscribe", oldStatus, "unsubscribed", "", "", reason)

	return nil
}

// Confirm 确认订阅
func (s *MailSubscriptionService) Confirm(ctx context.Context, email string) error {
	now := time.Now()
	return s.db.WithContext(ctx).Model(&models.MailSubscription{}).
		Where("email = ?", email).
		Updates(map[string]interface{}{
			"confirmed":    true,
			"confirmed_at": now,
			"updated_at":   now,
		}).Error
}

// GetByEmail 根据邮箱获取订阅
func (s *MailSubscriptionService) GetByEmail(ctx context.Context, email string) (*models.MailSubscription, error) {
	var subscription models.MailSubscription
	if err := s.db.WithContext(ctx).Where("email = ?", email).First(&subscription).Error; err != nil {
		return nil, err
	}
	return &subscription, nil
}

// List 获取订阅列表
func (s *MailSubscriptionService) List(ctx context.Context, status string, page, pageSize int) ([]models.MailSubscription, int64, error) {
	var subscriptions []models.MailSubscription
	var total int64

	query := s.db.WithContext(ctx).Model(&models.MailSubscription{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("created_at DESC").Find(&subscriptions).Error; err != nil {
		return nil, 0, err
	}

	return subscriptions, total, nil
}

// recordHistory 记录订阅历史
func (s *MailSubscriptionService) recordHistory(ctx context.Context, subscriptionID uint, action, oldStatus, newStatus, ipAddress, userAgent, reason string) {
	history := &models.MailSubscriptionHistory{
		SubscriptionID: subscriptionID,
		Action:         action,
		OldStatus:      oldStatus,
		NewStatus:      newStatus,
		IPAddress:      ipAddress,
		UserAgent:      userAgent,
		Reason:         reason,
	}
	s.db.WithContext(ctx).Create(history)
}

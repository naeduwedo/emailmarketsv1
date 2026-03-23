package models

import (
	"time"
)

// MailSubscription 邮件订阅
type MailSubscription struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Email     string         `gorm:"size:255;not null;uniqueIndex" json:"email"`
	Status    string         `gorm:"size:20;default:'active'" json:"status"` // active, unsubscribed
	Source    string         `gorm:"size:50" json:"source"`                  // website, newsletter, etc.
	Confirmed bool           `gorm:"default:false" json:"confirmed"`
	ConfirmedAt *time.Time   `json:"confirmed_at,omitempty"`
	IPAddress string         `gorm:"size:45" json:"ip_address"`
	UserAgent string         `gorm:"size:500" json:"user_agent"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

// TableName 指定表名
func (MailSubscription) TableName() string {
	return "mail_subscriptions"
}

// MailSubscriptionHistory 订阅历史记录
type MailSubscriptionHistory struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	SubscriptionID uint      `gorm:"not null;index" json:"subscription_id"`
	Action        string    `gorm:"size:50;not null" json:"action"` // subscribe, unsubscribe, update
	OldStatus     string    `gorm:"size:20" json:"old_status,omitempty"`
	NewStatus     string    `gorm:"size:20" json:"new_status,omitempty"`
	IPAddress     string    `gorm:"size:45" json:"ip_address"`
	UserAgent     string    `gorm:"size:500" json:"user_agent"`
	Reason        string    `gorm:"size:255" json:"reason,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

// TableName 指定表名
func (MailSubscriptionHistory) TableName() string {
	return "mail_subscription_histories"
}

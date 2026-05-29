package models

import (
	"time"
)

// MailSubscription 邮件订阅
type MailSubscription struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	Email       string     `gorm:"size:255;not null;uniqueIndex" json:"email"`
	Status      string     `gorm:"size:20;default:'active'" json:"status"` // active, unsubscribed
	Source      string     `gorm:"size:50" json:"source"`                  // website, newsletter, etc.
	Confirmed   bool       `gorm:"default:false" json:"confirmed"`
	ConfirmedAt *time.Time `json:"confirmed_at,omitempty"`
	IPAddress   string     `gorm:"size:45" json:"ip_address"`
	UserAgent   string     `gorm:"size:500" json:"user_agent"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// TableName 指定表名
func (MailSubscription) TableName() string {
	return "mail_subscriptions"
}

// MailSubscriptionHistory 订阅历史记录
type MailSubscriptionHistory struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	SubscriptionID uint      `gorm:"not null;index" json:"subscription_id"`
	Action         string    `gorm:"size:50;not null" json:"action"` // subscribe, unsubscribe, update
	OldStatus      string    `gorm:"size:20" json:"old_status,omitempty"`
	NewStatus      string    `gorm:"size:20" json:"new_status,omitempty"`
	IPAddress      string    `gorm:"size:45" json:"ip_address"`
	UserAgent      string    `gorm:"size:500" json:"user_agent"`
	Reason         string    `gorm:"size:255" json:"reason,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// TableName 指定表名
func (MailSubscriptionHistory) TableName() string {
	return "mail_subscription_histories"
}

// MarketingLead stores a discoverable or opt-in contact for compliant campaigns.
type MarketingLead struct {
	ID              uint       `gorm:"primaryKey" json:"id"`
	Email           string     `gorm:"size:255;not null;uniqueIndex" json:"email"`
	Name            string     `gorm:"size:120" json:"name"`
	Company         string     `gorm:"size:160" json:"company"`
	Source          string     `gorm:"size:80;index" json:"source"`
	SourceURL       string     `gorm:"size:500" json:"source_url"`
	Tags            string     `gorm:"size:500" json:"tags"`
	ConsentStatus   string     `gorm:"size:30;default:'unknown';index" json:"consent_status"` // unknown, opted_in, unsubscribed, bounced
	QualityScore    int        `gorm:"default:50" json:"quality_score"`
	LastContactedAt *time.Time `json:"last_contacted_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (MarketingLead) TableName() string {
	return "marketing_leads"
}

// MarketingCampaign is a reusable email campaign definition.
type MarketingCampaign struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:180;not null" json:"name"`
	Subject     string    `gorm:"size:255;not null" json:"subject"`
	PreviewText string    `gorm:"size:255" json:"preview_text"`
	BodyText    string    `gorm:"type:text" json:"body_text"`
	BodyHTML    string    `gorm:"type:text" json:"body_html"`
	Status      string    `gorm:"size:30;default:'draft';index" json:"status"` // draft, sending, sent
	TargetTags  string    `gorm:"size:500" json:"target_tags"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (MarketingCampaign) TableName() string {
	return "marketing_campaigns"
}

// MarketingEmailEvent records per-recipient delivery and engagement.
type MarketingEmailEvent struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	CampaignID uint       `gorm:"not null;index" json:"campaign_id"`
	LeadID     uint       `gorm:"not null;index" json:"lead_id"`
	Email      string     `gorm:"size:255;not null;index" json:"email"`
	EventType  string     `gorm:"size:30;not null;index" json:"event_type"` // sent, failed, opened, clicked, replied, unsubscribed
	Token      string     `gorm:"size:80;index" json:"token"`
	URL        string     `gorm:"size:800" json:"url,omitempty"`
	Message    string     `gorm:"size:500" json:"message,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	OccurredAt *time.Time `json:"occurred_at,omitempty"`
}

func (MarketingEmailEvent) TableName() string {
	return "marketing_email_events"
}

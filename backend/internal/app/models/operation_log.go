package models

import (
	"time"
)

// OperationLog 操作日志
type OperationLog struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	UserID       *uint          `gorm:"index" json:"user_id"`
	Username     string         `gorm:"size:100" json:"username"`
	Module       string         `gorm:"size:50;index" json:"module"`        // 模块: user, post, category, media, css, etc.
	Action       string         `gorm:"size:50;index" json:"action"`        // 操作: create, update, delete, login, logout, etc.
	ResourceType string         `gorm:"size:50" json:"resource_type"`       // 资源类型: User, Post, Category, etc.
	ResourceID   string         `gorm:"size:100;index" json:"resource_id"`   // 资源ID
	Description  string         `gorm:"type:text" json:"description"`       // 操作描述
	RequestMethod string        `gorm:"size:10" json:"request_method"`      // 请求方法: GET, POST, PUT, DELETE
	RequestPath  string         `gorm:"size:500" json:"request_path"`       // 请求路径
	RequestIP    string         `gorm:"size:45" json:"request_ip"`          // 请求IP
	UserAgent   string         `gorm:"size:500" json:"user_agent"`         // User-Agent
	StatusCode  int            `gorm:"size:10" json:"status_code"`         // 响应状态码
	ErrorMessage string         `gorm:"type:text" json:"error_message,omitempty"` // 错误信息
	OldValue    string         `gorm:"type:json" json:"old_value,omitempty"`    // 修改前的值 (JSON)
	NewValue    string         `gorm:"type:json" json:"new_value,omitempty"`    // 修改后的值 (JSON)
	Duration    int            `gorm:"size:20" json:"duration"`              // 请求耗时(毫秒)
	CreatedAt   time.Time     `json:"created_at"`
}

// TableName 指定表名
func (OperationLog) TableName() string {
	return "operation_logs"
}

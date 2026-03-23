package migrations

import (
	"github.com/clarkzhu2020/aidecms/internal/app/models"
	"github.com/clarkzhu2020/aidecms/pkg/database"
)

// CreateMailSubscriptionTables 创建邮件订阅相关表
func CreateMailSubscriptionTables(db *database.Database) error {
	return db.DB.AutoMigrate(
		&models.MailSubscription{},
		&models.MailSubscriptionHistory{},
		&models.OperationLog{},
	)
}

// MigrateMailSubscriptionTables 迁移邮件订阅表（供框架调用）
func MigrateMailSubscriptionTables() error {
	db := database.GetDB()
	if db == nil {
		return nil
	}
	return CreateMailSubscriptionTables(&database.Database{DB: db})
}

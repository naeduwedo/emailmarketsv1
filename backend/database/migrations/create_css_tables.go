package migrations

import (
	"github.com/clarkzhu2020/aidecms/internal/app/models"
	"github.com/clarkzhu2020/aidecms/pkg/database"
)

// CreateCSSTables 创建客服系统相关表
func CreateCSSTables(db *database.Database) error {
	// 自动迁移CSS相关模型
	return db.DB.AutoMigrate(
		&models.CSSSession{},
		&models.CSSMessage{},
		&models.KBDocument{},
		&models.KBChunk{},
		&models.CSAgent{},
		&models.CSTransfer{},
		&models.CSSFeedback{},
	)
}

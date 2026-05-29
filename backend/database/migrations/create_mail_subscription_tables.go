package migrations

import (
	"github.com/clarkzhu2020/aidecms/internal/app/models"
	"github.com/clarkzhu2020/aidecms/pkg/database"
)

// CreateMailSubscriptionTables creates mail subscription and email marketing tables.
func CreateMailSubscriptionTables(db *database.Database) error {
	if err := db.DB.AutoMigrate(
		&models.MarketingLead{},
		&models.MarketingCampaign{},
		&models.MarketingEmailEvent{},
	); err != nil {
		return err
	}

	return db.DB.AutoMigrate(
		&models.MailSubscription{},
		&models.MailSubscriptionHistory{},
		&models.OperationLog{},
	)
}

// MigrateMailSubscriptionTables migrates mail subscription tables for framework boot.
func MigrateMailSubscriptionTables() error {
	db := database.GetDB()
	if db == nil {
		return nil
	}
	return CreateMailSubscriptionTables(&database.Database{DB: db})
}

package migrations

import (
	"log"

	"github.com/clarkzhu2020/aidecms/internal/app/models"
	"gorm.io/gorm"
)

// CreateMoonPayTables 创建MoonPay相关数据表
func CreateMoonPayTables(db *gorm.DB) error {
	log.Println("Creating MoonPay tables...")

	// 创建moonpay_transactions表
	if err := db.AutoMigrate(&models.MoonPayTransaction{}); err != nil {
		return err
	}
	log.Println("Table moonpay_transactions created/updated")

	// 创建moonpay_webhooks表
	if err := db.AutoMigrate(&models.MoonPayWebhook{}); err != nil {
		return err
	}
	log.Println("Table moonpay_webhooks created/updated")

	log.Println("MoonPay tables created successfully")
	return nil
}

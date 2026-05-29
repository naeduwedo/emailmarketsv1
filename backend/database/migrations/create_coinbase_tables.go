package migrations

import (
	"log"

	"github.com/clarkzhu2020/aidecms/internal/app/models"
	"github.com/clarkzhu2020/aidecms/pkg/database"
	"gorm.io/gorm"
)

// CreateCoinbaseTables 鍒涘缓Coinbase鐩稿叧鏁版嵁琛?
func CreateCoinbaseTables(db *gorm.DB) error {
	log.Println("Creating Coinbase tables...")

	// 鍒涘缓coinbase_payment_links琛?
	if err := db.AutoMigrate(&models.CoinbasePaymentLink{}); err != nil {
		return err
	}
	log.Println("Table coinbase_payment_links created/updated")

	// 鍒涘缓coinbase_orders琛?
	if err := db.AutoMigrate(&models.CoinbaseOrder{}); err != nil {
		return err
	}
	log.Println("Table coinbase_orders created/updated")

	// 鍒涘缓coinbase_webhooks琛?
	if err := db.AutoMigrate(&models.CoinbaseWebhook{}); err != nil {
		return err
	}
	log.Println("Table coinbase_webhooks created/updated")

	log.Println("Coinbase tables created successfully")
	return nil
}

func main() {
	// 鍒濆鍖栨暟鎹簱杩炴帴
	dbConfig := &database.Config{
		Driver:   "sqlite",
		Database: "database/data.db",
		Debug:    true,
	}

	db := database.NewDatabase(dbConfig)
	if err := db.Connect(); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// 鑾峰彇GORM瀹炰緥
	gormDB := db.DB

	// 鍒涘缓Coinbase琛?
	if err := CreateCoinbaseTables(gormDB); err != nil {
		log.Fatalf("Failed to create Coinbase tables: %v", err)
	}

	log.Println("Migration completed successfully")
}

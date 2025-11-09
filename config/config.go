package config

import (
	"log"
	"os"
	"specconnect/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	dsn := os.Getenv("DATABASE_URL")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{}) // ✅ FIXED: capital 'C'
	if err != nil {
		log.Fatal("Failed to connect to DB:", err)
	}

	// Run migrations
	if err := db.AutoMigrate(&models.User{}, &models.RawMaterialSpec{}, &models.PackagingSpec{}, &models.AuditLog{}); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	db.AutoMigrate(
		&models.User{},
		&models.RawMaterialSpec{},
		&models.PackagingSpec{},
		&models.AuditLog{},
		&models.SpecVersion{}
		&models.Document{}, // ← Add this line
	)
}

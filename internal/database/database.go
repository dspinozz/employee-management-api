package database

import (
	"employee-management-api/internal/config"
	"employee-management-api/internal/models"
	"log"
	"os"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Connect(cfg *config.Config) error {
	var err error
	var dialector gorm.Dialector

	switch cfg.DatabaseType {
	case "postgres":
		dialector = postgres.Open(cfg.DatabaseURL)
	case "sqlite":
		dialector = sqlite.Open(cfg.DatabaseURL)
	default:
		dialector = sqlite.Open(cfg.DatabaseURL)
	}

	DB, err = gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		return err
	}

	// Configure connection pool
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}

	// Set connection pool settings
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	log.Println("Database connected successfully")

	// Auto migrate all models
	err = DB.AutoMigrate(
		&models.User{},
		&models.Company{},
		&models.Department{},
		&models.Employee{},
		&models.AuditLog{},
	)

	if err != nil {
		return err
	}

	log.Println("Database migrations completed")

	// Create default admin user only in development or if explicitly enabled
	if cfg.Environment == "development" || os.Getenv("CREATE_DEFAULT_ADMIN") == "true" {
		createDefaultAdmin(cfg)
	}

	return nil
}

func createDefaultAdmin(cfg *config.Config) {
	var count int64
	DB.Model(&models.User{}).Where("email = ?", "admin@example.com").Count(&count)

	if count == 0 {
		// Get password from env or use default (only in dev)
		adminPassword := os.Getenv("DEFAULT_ADMIN_PASSWORD")
		if adminPassword == "" && cfg.Environment == "development" {
			adminPassword = "admin123" // Only in development
		}

		if adminPassword == "" {
			log.Println("Skipping default admin creation: DEFAULT_ADMIN_PASSWORD not set")
			return
		}

		// Hash password
		hashedPassword, err := HashPassword(adminPassword)
		if err != nil {
			log.Println("Warning: Failed to hash default admin password:", err)
			return
		}

		adminUser := models.User{
			Email:    "admin@example.com",
			Password: hashedPassword,
			Role:     models.RoleAdmin,
			Name:     "Admin User",
		}

		if err := DB.Create(&adminUser).Error; err != nil {
			log.Println("Warning: Failed to create default admin:", err)
			return
		}

		log.Printf("Default admin user created: admin@example.com")
		if cfg.Environment == "development" {
			log.Println("⚠️  WARNING: Change default admin password in production!")
		}
	}
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

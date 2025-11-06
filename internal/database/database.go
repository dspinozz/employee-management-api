package database

import (
	"employee-management-api/internal/config"
	"employee-management-api/internal/models"
	"log"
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

	if cfg.DatabaseType == "postgres" {
		dialector = postgres.Open(cfg.DatabaseURL)
	} else {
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

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Run migrations
	if err := AutoMigrate(); err != nil {
		return err
	}

	// Create default admin user
	createDefaultAdmin()

	log.Println("Database connected successfully")
	return nil
}

func AutoMigrate() error {
	return DB.AutoMigrate(
		&models.User{},
		&models.Company{},
		&models.Department{},
		&models.Employee{},
		&models.AuditLog{},
	)
}

func createDefaultAdmin() {
	var count int64
	DB.Model(&models.User{}).Where("email = ?", "admin@example.com").Count(&count)

	if count == 0 {
		// Hash default password "admin123"
		hashedPassword, err := HashPassword("admin123")
		if err != nil {
			log.Println("Warning: Failed to hash default admin password")
			return
		}

		adminUser := models.User{
			Email:    "admin@example.com",
			Password: hashedPassword,
			Role:     models.RoleAdmin,
			Name:     "Admin User",
		}

		DB.Create(&adminUser)
		log.Println("Default admin user created: admin@example.com / admin123")
	}
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

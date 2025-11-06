package database

import (
	"context"
	"database/sql"
	"time"

	"gorm.io/gorm"
)

func HealthCheck() error {
	if DB == nil {
		return gorm.ErrRecordNotFound
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return sqlDB.PingContext(ctx)
}

func GetStats() (sql.DBStats, error) {
	if DB == nil {
		return sql.DBStats{}, gorm.ErrRecordNotFound
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return sql.DBStats{}, err
	}

	return sqlDB.Stats(), nil
}

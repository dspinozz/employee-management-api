package database

import (
	"context"
	"time"
)

// HealthCheck checks if the database is healthy
func HealthCheck() error {
	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return sqlDB.PingContext(ctx)
}


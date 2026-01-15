package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort     string
	DatabaseURL    string
	DatabaseType   string // "postgres" or "sqlite"
	JWTSecret      string
	JWTExpiration  int    // hours
	Environment    string // "development" or "production"
	AllowedOrigins []string
}

func LoadConfig() (*Config, error) {
	// Load .env file if it exists (optional)
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "9001" // Using port 9001 (8081 is occupied by another service)
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "employee_management.db" // Default SQLite
	}

	dbType := os.Getenv("DATABASE_TYPE")
	if dbType == "" {
		dbType = "sqlite"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "your-secret-key-change-in-production" // Change in production!
	}

	jwtExpStr := os.Getenv("JWT_EXPIRATION_HOURS")
	jwtExp := 24 // default 24 hours
	if jwtExpStr != "" {
		if exp, err := strconv.Atoi(jwtExpStr); err == nil {
			jwtExp = exp
		}
	}

	env := os.Getenv("ENVIRONMENT")
	if env == "" {
		env = "development"
	}

	// Parse allowed origins
	allowedOrigins := []string{"*"} // Default to all
	if origins := os.Getenv("ALLOWED_ORIGINS"); origins != "" {
		allowedOrigins = []string{}
		for _, origin := range strings.Split(origins, ",") {
			allowedOrigins = append(allowedOrigins, strings.TrimSpace(origin))
		}
	}

	return &Config{
		ServerPort:     port,
		DatabaseURL:    dbURL,
		DatabaseType:   dbType,
		JWTSecret:      jwtSecret,
		JWTExpiration:  jwtExp,
		Environment:    env,
		AllowedOrigins: allowedOrigins,
	}, nil
}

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
	Environment    string
	AllowedOrigins []string
}

func LoadConfig() (*Config, error) {
	// Load .env file if it exists (optional)
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081" // Changed from 8080 to 8081 (8080 is occupied)
	}

	databaseType := os.Getenv("DATABASE_TYPE")
	if databaseType == "" {
		databaseType = "sqlite"
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		if databaseType == "sqlite" {
			databaseURL = "./employee.db"
		} else {
			databaseURL = "postgres://user:password@localhost:5432/employee_db?sslmode=disable"
		}
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "default-secret-key-change-in-production-min-32-characters"
	}

	environment := os.Getenv("ENVIRONMENT")
	if environment == "" {
		environment = "development"
	}

	// Parse allowed origins
	allowedOriginsStr := os.Getenv("ALLOWED_ORIGINS")
	var allowedOrigins []string
	if allowedOriginsStr != "" {
		allowedOrigins = strings.Split(allowedOriginsStr, ",")
		for i := range allowedOrigins {
			allowedOrigins[i] = strings.TrimSpace(allowedOrigins[i])
		}
	} else {
		allowedOrigins = []string{"http://localhost:3000", "http://localhost:8080"}
	}

	return &Config{
		ServerPort:     port,
		DatabaseURL:    databaseURL,
		DatabaseType:   databaseType,
		JWTSecret:      jwtSecret,
		Environment:    environment,
		AllowedOrigins: allowedOrigins,
	}, nil
}

func (c *Config) IsProduction() bool {
	return c.Environment == "production"
}

func (c *Config) GetPortInt() int {
	port, _ := strconv.Atoi(c.ServerPort)
	return port
}

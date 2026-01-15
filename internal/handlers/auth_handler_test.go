package handlers

import (
	"employee-management-api/internal/config"
	"employee-management-api/internal/database"
	"employee-management-api/internal/models"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	// Migrate
	db.AutoMigrate(&models.User{})

	// Set global DB for handlers
	database.DB = db

	return db
}

func TestAuthHandler_Register(t *testing.T) {
	setupTestDB(t)
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{
		JWTSecret:     "test-secret-key",
		JWTExpiration: 24,
	}

	handler := NewAuthHandler(cfg)

	tests := []struct {
		name           string
		payload        interface{}
		expectedStatus int
		checkResponse   func(*testing.T, *httptest.ResponseRecorder)
	}{
		{
			name: "successful registration",
			payload: RegisterRequest{
				Email:    "test@example.com",
				Password: "password123",
				Name:     "Test User",
				Role:     "employee",
			},
			expectedStatus: http.StatusCreated,
			checkResponse: func(t *testing.T, w *httptest.ResponseRecorder) {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.True(t, response["success"].(bool))
				assert.NotNil(t, response["data"])
			},
		},
		{
			name: "duplicate email",
			payload: RegisterRequest{
				Email:    "test@example.com",
				Password: "password123",
				Name:     "Test User",
			},
			expectedStatus: http.StatusConflict,
		},
		{
			name: "invalid email",
			payload: RegisterRequest{
				Email:    "invalid-email",
				Password: "password123",
				Name:     "Test User",
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "short password",
			payload: RegisterRequest{
				Email:    "test2@example.com",
				Password: "short",
				Name:     "Test User",
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset DB for each test
			setupTestDB(t)

			// Create first user for duplicate test
			if tt.name == "duplicate email" {
				user := models.User{
					Email:    "test@example.com",
					Password: "hashed",
					Name:     "Existing User",
					Role:     models.RoleEmployee,
				}
				database.DB.Create(&user)
			}

			body, _ := json.Marshal(tt.payload)
			req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = req

			handler.Register(c)

			assert.Equal(t, tt.expectedStatus, w.Code)
			if tt.checkResponse != nil {
				tt.checkResponse(t, w)
			}
		})
	}
}

func TestAuthHandler_Login(t *testing.T) {
	setupTestDB(t)
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{
		JWTSecret:     "test-secret-key",
		JWTExpiration: 24,
	}

	handler := NewAuthHandler(cfg)

	// Create test user
	hashedPassword, _ := database.HashPassword("password123")
	user := models.User{
		Email:    "test@example.com",
		Password: hashedPassword,
		Name:     "Test User",
		Role:     models.RoleEmployee,
	}
	database.DB.Create(&user)

	tests := []struct {
		name           string
		payload        LoginRequest
		expectedStatus int
	}{
		{
			name: "successful login",
			payload: LoginRequest{
				Email:    "test@example.com",
				Password: "password123",
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "wrong password",
			payload: LoginRequest{
				Email:    "test@example.com",
				Password: "wrongpassword",
			},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name: "user not found",
			payload: LoginRequest{
				Email:    "nonexistent@example.com",
				Password: "password123",
			},
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.payload)
			req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = req

			handler.Login(c)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.True(t, response["success"].(bool))
				assert.NotNil(t, response["data"].(map[string]interface{})["token"])
			}
		})
	}
}


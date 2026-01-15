package middleware

import (
	"employee-management-api/internal/config"
	"employee-management-api/internal/database"
	"employee-management-api/internal/models"
	"employee-management-api/pkg/auth"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDBForMiddleware(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	db.AutoMigrate(&models.User{})
	database.DB = db

	return db
}

func TestAuthMiddleware(t *testing.T) {
	setupTestDBForMiddleware(t)
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{
		JWTSecret:     "test-secret-key",
		JWTExpiration: 24,
	}

	// Create test user
	hashedPassword, _ := database.HashPassword("password123")
	user := models.User{
		Email:    "test@example.com",
		Password: hashedPassword,
		Name:     "Test User",
		Role:     models.RoleEmployee,
	}
	database.DB.Create(&user)

	// Generate valid token
	token, _ := auth.GenerateToken(&user, cfg)

	tests := []struct {
		name           string
		authHeader     string
		expectedStatus int
		shouldSetUser  bool
	}{
		{
			name:           "valid token",
			authHeader:     "Bearer " + token,
			expectedStatus: http.StatusOK,
			shouldSetUser:  true,
		},
		{
			name:           "missing header",
			authHeader:     "",
			expectedStatus: http.StatusUnauthorized,
			shouldSetUser:  false,
		},
		{
			name:           "invalid format",
			authHeader:     "Invalid " + token,
			expectedStatus: http.StatusUnauthorized,
			shouldSetUser:  false,
		},
		{
			name:           "invalid token",
			authHeader:     "Bearer invalid-token",
			expectedStatus: http.StatusUnauthorized,
			shouldSetUser:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/test", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = req

			handler := AuthMiddleware(cfg)
			handler(c)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.shouldSetUser {
				user, exists := c.Get("user")
				assert.True(t, exists)
				assert.NotNil(t, user)
			}
		})
	}
}

func TestRequireRole(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		userRole       models.UserRole
		allowedRoles   []models.UserRole
		expectedStatus int
	}{
		{
			name:           "admin accessing admin route",
			userRole:       models.RoleAdmin,
			allowedRoles:   []models.UserRole{models.RoleAdmin},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "employee accessing admin route",
			userRole:       models.RoleEmployee,
			allowedRoles:   []models.UserRole{models.RoleAdmin},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "manager accessing manager route",
			userRole:       models.RoleManager,
			allowedRoles:   []models.UserRole{models.RoleManager, models.RoleAdmin},
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/test", nil)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = req
			c.Set("userRole", tt.userRole)

			handler := RequireRole(tt.allowedRoles...)
			handler(c)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}


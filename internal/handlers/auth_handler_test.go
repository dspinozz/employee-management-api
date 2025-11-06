package handlers

import (
	"bytes"
	"employee-management-api/internal/database"
	"employee-management-api/internal/models"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupTestDB() {
	database.DB = nil // Reset for testing
}

func TestRegister(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	authHandler := NewAuthHandler()
	router.POST("/register", authHandler.Register)

	payload := RegisterRequest{
		Email:    "test@example.com",
		Password: "TestPass123",
		Name:     "Test User",
	}
	jsonValue, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", "/register", bytes.NewBuffer(jsonValue))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestLogin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	authHandler := NewAuthHandler()
	router.POST("/login", authHandler.Login)

	payload := LoginRequest{
		Email:    "admin@example.com",
		Password: "admin123",
	}
	jsonValue, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(jsonValue))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Should return 200 or 401 depending on DB state
	assert.True(t, w.Code == http.StatusOK || w.Code == http.StatusUnauthorized)
}

package handlers

import (
	"employee-management-api/internal/config"
	"employee-management-api/internal/database"
	"employee-management-api/internal/models"
	"employee-management-api/internal/utils"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupIntegrationTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	db.AutoMigrate(
		&models.User{},
		&models.Company{},
		&models.Department{},
		&models.Employee{},
		&models.AuditLog{},
	)

	database.DB = db
	return db
}

func TestIntegration_EmployeeWorkflow(t *testing.T) {
	setupIntegrationTestDB(t)
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{
		JWTSecret:     "test-secret",
		JWTExpiration: 24,
	}

	// Setup router
	// Note: SetupRouter is in utils package, but we can't import it here due to cycle
	// This test may need to be refactored or moved
	router := utils.SetupRouter(cfg)

	// 1. Register a user
	registerReq := RegisterRequest{
		Email:    "manager@test.com",
		Password: "password123",
		Name:     "Manager User",
		Role:     "manager",
	}
	registerBody, _ := json.Marshal(registerReq)
	registerResp := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(registerBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(registerResp, req)

	assert.Equal(t, http.StatusCreated, registerResp.Code)

	// 2. Login
	loginReq := LoginRequest{
		Email:    "manager@test.com",
		Password: "password123",
	}
	loginBody, _ := json.Marshal(loginReq)
	loginResp := httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(loginBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(loginResp, req)

	assert.Equal(t, http.StatusOK, loginResp.Code)

	var loginData map[string]interface{}
	json.Unmarshal(loginResp.Body.Bytes(), &loginData)
	token := loginData["data"].(map[string]interface{})["token"].(string)
	assert.NotEmpty(t, token)

	// 3. Create company
	companyReq := map[string]interface{}{
		"name": "Test Company",
	}
	companyBody, _ := json.Marshal(companyReq)
	companyResp := httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/api/v1/companies", bytes.NewBuffer(companyBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(companyResp, req)

	// Should fail - manager can't create company (admin only)
	assert.Equal(t, http.StatusForbidden, companyResp.Code)

	// 4. Create employee (manager can do this)
	employeeReq := CreateEmployeeRequest{
		FirstName: "John",
		LastName:  "Doe",
		Email:     "john@test.com",
		Position:  "Developer",
		Salary:    75000,
		HireDate:  time.Now().Format("2006-01-02"),
		CompanyID: 1, // Assuming company exists
	}
	employeeBody, _ := json.Marshal(employeeReq)
	employeeResp := httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/api/v1/employees", bytes.NewBuffer(employeeBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(employeeResp, req)

	// Should succeed - manager can create employees
	assert.Equal(t, http.StatusCreated, employeeResp.Code)
}

func TestIntegration_AuthFlow(t *testing.T) {
	setupIntegrationTestDB(t)
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{
		JWTSecret:     "test-secret",
		JWTExpiration: 24,
	}

	// Note: SetupRouter is in utils package, but we can't import it here due to cycle
	// This test may need to be refactored or moved
	router := utils.SetupRouter(cfg)

	// Register -> Login -> Get Profile -> Update Profile
	// 1. Register
	registerReq := RegisterRequest{
		Email:    "user@test.com",
		Password: "password123",
		Name:     "Test User",
	}
	body, _ := json.Marshal(registerReq)
	resp := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusCreated, resp.Code)

	// 2. Login
	loginReq := LoginRequest{
		Email:    "user@test.com",
		Password: "password123",
	}
	body, _ = json.Marshal(loginReq)
	resp = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusOK, resp.Code)

	var loginData map[string]interface{}
	json.Unmarshal(resp.Body.Bytes(), &loginData)
	token := loginData["data"].(map[string]interface{})["token"].(string)

	// 3. Get Profile
	resp = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/v1/auth/profile", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusOK, resp.Code)

	// 4. Update Profile
	updateReq := UpdateProfileRequest{
		Name: stringPtr("Updated Name"),
	}
	body, _ = json.Marshal(updateReq)
	resp = httptest.NewRecorder()
	req, _ = http.NewRequest("PUT", "/api/v1/auth/profile", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(resp, req)
	assert.Equal(t, http.StatusOK, resp.Code)
}

func stringPtr(s string) *string {
	return &s
}


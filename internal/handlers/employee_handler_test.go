package handlers

import (
	"employee-management-api/internal/database"
	"employee-management-api/internal/models"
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

func setupTestDBForEmployee(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	db.AutoMigrate(&models.Company{}, &models.Department{}, &models.Employee{})
	database.DB = db

	// Create test company
	company := models.Company{
		Name: "Test Company",
	}
	db.Create(&company)

	// Create test department
	department := models.Department{
		Name:      "Test Department",
		CompanyID: company.ID,
	}
	db.Create(&department)

	return db
}

func TestEmployeeHandler_CreateEmployee(t *testing.T) {
	setupTestDBForEmployee(t)
	gin.SetMode(gin.TestMode)

	handler := NewEmployeeHandler()

	// Get company ID
	var company models.Company
	database.DB.First(&company)

	payload := CreateEmployeeRequest{
		FirstName:    "John",
		LastName:     "Doe",
		Email:        "john@example.com",
		Position:     "Developer",
		Salary:       75000,
		HireDate:     time.Now().Format("2006-01-02"),
		CompanyID:    company.ID,
	}

	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", "/api/v1/employees", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.CreateEmployee(c)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.True(t, response["success"].(bool))
}

func TestEmployeeHandler_GetEmployees(t *testing.T) {
	setupTestDBForEmployee(t)
	gin.SetMode(gin.TestMode)

	handler := NewEmployeeHandler()

	// Create test employees
	var company models.Company
	database.DB.First(&company)

	employee := models.Employee{
		FirstName: "John",
		LastName:  "Doe",
		Email:     "john@example.com",
		Position:  "Developer",
		Salary:    75000,
		HireDate:  time.Now(),
		CompanyID: company.ID,
	}
	database.DB.Create(&employee)

	req, _ := http.NewRequest("GET", "/api/v1/employees", nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	handler.GetEmployees(c)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.True(t, response["success"].(bool))
	assert.NotNil(t, response["data"])
}


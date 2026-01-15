package handlers

import (
	"employee-management-api/internal/database"
	"employee-management-api/internal/models"
	"employee-management-api/pkg/validator"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type EmployeeHandler struct{}

func NewEmployeeHandler() *EmployeeHandler {
	return &EmployeeHandler{}
}

type CreateEmployeeRequest struct {
	FirstName    string    `json:"first_name" binding:"required"`
	LastName     string    `json:"last_name" binding:"required"`
	Email        string    `json:"email" binding:"required"`
	Phone        string    `json:"phone"`
	Position     string    `json:"position" binding:"required"`
	Salary       float64   `json:"salary"`
	HireDate     time.Time `json:"hire_date" binding:"required"`
	CompanyID    uint      `json:"company_id" binding:"required"`
	DepartmentID *uint     `json:"department_id"`
}

type UpdateEmployeeRequest struct {
	FirstName    *string    `json:"first_name"`
	LastName     *string    `json:"last_name"`
	Email        *string    `json:"email"`
	Phone        *string    `json:"phone"`
	Position     *string    `json:"position"`
	Salary       *float64   `json:"salary"`
	HireDate     *time.Time `json:"hire_date"`
	DepartmentID *uint      `json:"department_id"`
}

func (h *EmployeeHandler) Create(c *gin.Context) {
	var req CreateEmployeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := validator.ValidateEmail(req.Email); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if email already exists
	var existing models.Employee
	if err := database.DB.Where("email = ?", req.Email).First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Employee with this email already exists"})
		return
	}

	var deptID uint
	if req.DepartmentID != nil {
		deptID = *req.DepartmentID
	}
	employee := models.Employee{
		FirstName:    req.FirstName,
		LastName:      req.LastName,
		Email:         req.Email,
		Phone:         req.Phone,
		Position:      req.Position,
		Salary:        req.Salary,
		HireDate:      req.HireDate,
		CompanyID:     req.CompanyID,
		DepartmentID:  deptID,
	}

	if err := database.DB.Create(&employee).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create employee"})
		return
	}

	database.DB.Preload("Company").Preload("Department").First(&employee, employee.ID)

	c.JSON(http.StatusCreated, employee)
}

func (h *EmployeeHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	companyID := c.Query("company_id")
	departmentID := c.Query("department_id")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	var employees []models.Employee
	var total int64

	query := database.DB.Model(&models.Employee{})

	if companyID != "" {
		query = query.Where("company_id = ?", companyID)
	}
	if departmentID != "" {
		query = query.Where("department_id = ?", departmentID)
	}

	query.Count(&total)
	query.Preload("Company").Preload("Department").
		Offset(offset).Limit(limit).Find(&employees)

	c.JSON(http.StatusOK, gin.H{
		"data":  employees,
		"page":  page,
		"limit": limit,
		"total": total,
	})
}

func (h *EmployeeHandler) Get(c *gin.Context) {
	id := c.Param("id")

	var employee models.Employee
	if err := database.DB.Preload("Company").Preload("Department").
		Where("id = ?", id).First(&employee).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Employee not found"})
		return
	}

	c.JSON(http.StatusOK, employee)
}

func (h *EmployeeHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var employee models.Employee
	if err := database.DB.Where("id = ?", id).First(&employee).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Employee not found"})
		return
	}

	var req UpdateEmployeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Email != nil {
		if err := validator.ValidateEmail(*req.Email); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		employee.Email = *req.Email
	}
	if req.FirstName != nil {
		employee.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		employee.LastName = *req.LastName
	}
	if req.Phone != nil {
		employee.Phone = *req.Phone
	}
	if req.Position != nil {
		employee.Position = *req.Position
	}
	if req.Salary != nil {
		employee.Salary = *req.Salary
	}
	if req.HireDate != nil {
		employee.HireDate = *req.HireDate
	}
	if req.DepartmentID != nil {
		employee.DepartmentID = *req.DepartmentID
	}

	if err := database.DB.Save(&employee).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update employee"})
		return
	}

	database.DB.Preload("Company").Preload("Department").First(&employee, employee.ID)

	c.JSON(http.StatusOK, employee)
}

func (h *EmployeeHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	var employee models.Employee
	if err := database.DB.Where("id = ?", id).First(&employee).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Employee not found"})
		return
	}

	if err := database.DB.Delete(&employee).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete employee"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Employee deleted successfully"})
}

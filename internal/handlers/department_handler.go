package handlers

import (
	"employee-management-api/internal/database"
	"employee-management-api/internal/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type DepartmentHandler struct{}

func NewDepartmentHandler() *DepartmentHandler {
	return &DepartmentHandler{}
}

type CreateDepartmentRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	CompanyID   uint   `json:"company_id" binding:"required"`
}

type UpdateDepartmentRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

func (h *DepartmentHandler) Create(c *gin.Context) {
	var req CreateDepartmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	department := models.Department{
		Name:        req.Name,
		Description: req.Description,
		CompanyID:   req.CompanyID,
	}

	if err := database.DB.Create(&department).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create department"})
		return
	}

	database.DB.Preload("Company").First(&department, department.ID)

	c.JSON(http.StatusCreated, department)
}

func (h *DepartmentHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	companyID := c.Query("company_id")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	var departments []models.Department
	var total int64

	query := database.DB.Model(&models.Department{})

	if companyID != "" {
		query = query.Where("company_id = ?", companyID)
	}

	query.Count(&total)
	query.Preload("Company").Preload("Employees").
		Offset(offset).Limit(limit).Find(&departments)

	c.JSON(http.StatusOK, gin.H{
		"data":  departments,
		"page":  page,
		"limit": limit,
		"total": total,
	})
}

func (h *DepartmentHandler) Get(c *gin.Context) {
	id := c.Param("id")

	var department models.Department
	if err := database.DB.Preload("Company").Preload("Employees").
		Where("id = ?", id).First(&department).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Department not found"})
		return
	}

	c.JSON(http.StatusOK, department)
}

func (h *DepartmentHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var department models.Department
	if err := database.DB.Where("id = ?", id).First(&department).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Department not found"})
		return
	}

	var req UpdateDepartmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Name != nil {
		department.Name = *req.Name
	}
	if req.Description != nil {
		department.Description = *req.Description
	}

	if err := database.DB.Save(&department).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update department"})
		return
	}

	database.DB.Preload("Company").First(&department, department.ID)

	c.JSON(http.StatusOK, department)
}

func (h *DepartmentHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	var department models.Department
	if err := database.DB.Where("id = ?", id).First(&department).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Department not found"})
		return
	}

	if err := database.DB.Delete(&department).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete department"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Department deleted successfully"})
}

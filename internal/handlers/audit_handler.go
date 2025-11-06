package handlers

import (
	"employee-management-api/internal/database"
	"employee-management-api/internal/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AuditHandler struct{}

func NewAuditHandler() *AuditHandler {
	return &AuditHandler{}
}

func (h *AuditHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	userID := c.Query("user_id")
	resource := c.Query("resource")
	action := c.Query("action")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	var logs []models.AuditLog
	var total int64

	query := database.DB.Model(&models.AuditLog{})

	if userID != "" {
		query = query.Where("user_id = ?", userID)
	}
	if resource != "" {
		query = query.Where("resource = ?", resource)
	}
	if action != "" {
		query = query.Where("action = ?", action)
	}

	query.Count(&total)
	query.Preload("User").Order("created_at DESC").
		Offset(offset).Limit(limit).Find(&logs)

	c.JSON(http.StatusOK, gin.H{
		"data":  logs,
		"page":  page,
		"limit": limit,
		"total": total,
	})
}

func (h *AuditHandler) Get(c *gin.Context) {
	id := c.Param("id")

	var log models.AuditLog
	if err := database.DB.Preload("User").
		Where("id = ?", id).First(&log).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Audit log not found"})
		return
	}

	c.JSON(http.StatusOK, log)
}

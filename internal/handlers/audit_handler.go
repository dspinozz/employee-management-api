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

// GetAuditLogs returns audit logs with pagination
func (h *AuditHandler) GetAuditLogs(c *gin.Context) {
	var logs []models.AuditLog
	query := database.DB.Preload("User").Order("created_at DESC")

	// Filter by user_id
	if userIDStr := c.Query("user_id"); userIDStr != "" {
		if id, err := strconv.ParseUint(userIDStr, 10, 32); err == nil {
			query = query.Where("user_id = ?", uint(id))
		}
	}

	// Filter by resource
	if resource := c.Query("resource"); resource != "" {
		query = query.Where("resource = ?", resource)
	}

	// Filter by action
	if action := c.Query("action"); action != "" {
		query = query.Where("action = ?", action)
	}

	// Pagination
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset := (page - 1) * limit

	// Get total count
	var total int64
	query.Model(&models.AuditLog{}).Count(&total)

	// Fetch logs
	if err := query.Offset(offset).Limit(limit).Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch audit logs"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": logs, "page": page, "limit": limit, "total": total})
}

// GetAuditLog returns a single audit log by ID
func (h *AuditHandler) GetAuditLog(c *gin.Context) {
	id := c.Param("id")
	var log models.AuditLog

	if err := database.DB.Preload("User").First(&log, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Audit log not found"})
		return
	}

	c.JSON(http.StatusOK, log)
}

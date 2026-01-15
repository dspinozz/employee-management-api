package utils

import (
	"employee-management-api/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response represents a standard API response
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

// Meta represents pagination metadata
type Meta struct {
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
	Count int   `json:"count"`
}

// SuccessResponse sends a successful response
func SuccessResponse(c *gin.Context, statusCode int, data interface{}) {
	c.JSON(statusCode, Response{
		Success: true,
		Data:    data,
	})
}

// ErrorResponse sends an error response
func ErrorResponse(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, Response{
		Success: false,
		Error:   message,
	})
}

// PaginatedResponse sends a paginated response
func PaginatedResponse(c *gin.Context, data interface{}, page, limit int, total int64) {
	// Calculate count
	count := 0
	if data != nil {
		switch v := data.(type) {
		case []interface{}:
			count = len(v)
		default:
			// Try reflection or type assertion for slices
			if arr, ok := data.([]models.Employee); ok {
				count = len(arr)
			} else if arr, ok := data.([]models.Department); ok {
				count = len(arr)
			} else if arr, ok := data.([]models.Company); ok {
				count = len(arr)
			} else if arr, ok := data.([]models.AuditLog); ok {
				count = len(arr)
			} else {
				count = 1
			}
		}
	}

	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    data,
		Meta: &Meta{
			Page:  page,
			Limit: limit,
			Total: total,
			Count: count,
		},
	})
}

package handlers

import (
	"employee-management-api/internal/database"
	"net/http"

	"github.com/gin-gonic/gin"
)

// HealthCheckHandler handles health check requests
func HealthCheckHandler(c *gin.Context) {
	// Check database connection
	if err := database.HealthCheck(); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "unhealthy",
			"error":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

package middleware

import (
	"employee-management-api/internal/database"
	"employee-management-api/internal/models"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func AuditLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip audit for health checks and public endpoints
		if c.Request.URL.Path == "/api/v1/health" ||
			strings.HasPrefix(c.Request.URL.Path, "/api/v1/auth/") {
			c.Next()
			return
		}

		// Get user ID from context (set by auth middleware)
		userID, exists := c.Get("userID")
		if !exists {
			c.Next()
			return
		}

		// Determine action from HTTP method
		action := strings.ToLower(c.Request.Method)
		if action == "put" || action == "patch" {
			action = "update"
		}

		// Determine resource from URL path
		resource := "unknown"
		pathParts := strings.Split(strings.Trim(c.Request.URL.Path, "/"), "/")
		if len(pathParts) >= 3 {
			resource = pathParts[2] // e.g., /api/v1/employees -> "employees"
		}

		// Try to get resource ID from URL parameter
		resourceID := uint(0)
		if idParam := c.Param("id"); idParam != "" {
			if id, err := strconv.ParseUint(idParam, 10, 32); err == nil {
				resourceID = uint(id)
			}
		}

		// Capture request details
		var requestBody interface{}
		if c.Request.Body != nil {
			bodyBytes := make([]byte, 0)
			if c.Request.GetBody != nil {
				if body, err := c.Request.GetBody(); err == nil {
					bodyBytes, _ = json.Marshal(body)
				}
			}
			if len(bodyBytes) > 0 {
				json.Unmarshal(bodyBytes, &requestBody)
			}
		}

		details := ""
		if requestBody != nil {
			if detailsBytes, err := json.Marshal(requestBody); err == nil {
				details = string(detailsBytes)
			}
		}

		// Create audit log entry
		auditLog := models.AuditLog{
			UserID:     userID.(uint),
			Action:     action,
			Resource:   resource,
			ResourceID: resourceID,
			Details:    details,
			IPAddress:  c.ClientIP(),
			UserAgent:  c.Request.UserAgent(),
			CreatedAt:  time.Now(),
		}

		// Save audit log (async to not block request)
		go func() {
			if database.DB != nil {
				database.DB.Create(&auditLog)
			}
		}()

		c.Next()
	}
}

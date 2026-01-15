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
		// Skip audit logging for GET requests (or you can log them too)
		if c.Request.Method == "GET" {
			c.Next()
			return
		}

		// Get user info from context (set by auth middleware)
		userID, _ := c.Get("userID")
		var userIDPtr *uint
		if uid, ok := userID.(uint); ok {
			userIDPtr = &uid
		}

		// Get request details
		action := getActionFromMethod(c.Request.Method)
		resource := getResourceFromPath(c.FullPath())

		// Try to get resource ID from URL parameter
		resourceID := uint(0)
		if idParam := c.Param("id"); idParam != "" {
			if id, err := strconv.ParseUint(idParam, 10, 32); err == nil {
				resourceID = uint(id)
			}
		}

		// Store original response writer to capture response
		blw := &bodyLogWriter{body: gin.H{}, ResponseWriter: c.Writer}
		c.Writer = blw

		// Process request
		c.Next()

		// Extract resource ID from response if not already set
		if resourceID == 0 {
			if responseBody, ok := blw.body["data"].(map[string]interface{}); ok {
				if id, exists := responseBody["id"]; exists {
					if idFloat, ok := id.(float64); ok {
						resourceID = uint(idFloat)
					}
				}
			}
		}

		// Get request details
		details := ""
		if c.Request.URL != nil {
			details = c.Request.Method + " " + c.Request.URL.Path
		}

		// Create audit log entry
		auditLog := models.AuditLog{
			UserID:     userIDPtr,
			Action:     action,
			Resource:   resource,
			ResourceID: resourceID,
			Details:    details,
			IPAddress:  c.ClientIP(),
			UserAgent:  c.Request.UserAgent(),
			CreatedAt:  time.Now(),
		}

		// Save audit log asynchronously
		go func() {
			database.DB.Create(&auditLog)
		}()
	}
}

type bodyLogWriter struct {
	gin.ResponseWriter
	body gin.H
}

func (w *bodyLogWriter) Write(b []byte) (int, error) {
	json.Unmarshal(b, &w.body)
	return w.ResponseWriter.Write(b)
}

func getActionFromMethod(method string) string {
	switch method {
	case "POST":
		return "CREATE"
	case "PUT", "PATCH":
		return "UPDATE"
	case "DELETE":
		return "DELETE"
	case "GET":
		return "READ"
	default:
		return "UNKNOWN"
	}
}

func getResourceFromPath(path string) string {
	if path == "" {
		return "unknown"
	}

	// Extract resource from path like /api/v1/employees -> employees
	for _, prefix := range []string{"/api/v1/", "/api/v1"} {
		if strings.HasPrefix(path, prefix) {
			path = strings.TrimPrefix(path, prefix)
			break
		}
	}

	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) > 0 {
		return parts[0]
	}

	return "unknown"
}

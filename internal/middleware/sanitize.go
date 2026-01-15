package middleware

import (
	"html"
	"strings"

	"github.com/gin-gonic/gin"
)

// SanitizeMiddleware sanitizes input to prevent XSS
func SanitizeMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Sanitize query parameters
		for key, values := range c.Request.URL.Query() {
			sanitized := make([]string, len(values))
			for i, v := range values {
				sanitized[i] = html.EscapeString(strings.TrimSpace(v))
			}
			c.Request.URL.Query()[key] = sanitized
		}

		c.Next()
	}
}


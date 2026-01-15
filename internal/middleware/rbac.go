package middleware

import (
	"employee-management-api/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// RequireRole checks if the user has one of the required roles
func RequireRole(allowedRoles ...models.UserRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("userRole")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User role not found"})
			c.Abort()
			return
		}

		// Proper type assertion with error checking
		role, ok := userRole.(models.UserRole)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid user role type"})
			c.Abort()
			return
		}

		for _, allowedRole := range allowedRoles {
			if role == allowedRole {
				c.Next()
				return
			}
		}

		c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
		c.Abort()
	}
}

// RequireAdmin checks if the user is an admin
func RequireAdmin() gin.HandlerFunc {
	return RequireRole(models.RoleAdmin)
}

// RequireManagerOrAdmin checks if the user is a manager or admin
func RequireManagerOrAdmin() gin.HandlerFunc {
	return RequireRole(models.RoleAdmin, models.RoleManager)
}

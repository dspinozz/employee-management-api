package utils

import (
	"employee-management-api/internal/config"
	"employee-management-api/internal/handlers"
	"employee-management-api/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter(cfg *config.Config) *gin.Engine {
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(middleware.RequestIDMiddleware())
	router.Use(middleware.CORSMiddleware(cfg))
	router.Use(middleware.RecoveryMiddleware())
	router.Use(middleware.TimeoutMiddleware())
	router.Use(middleware.AuditLogMiddleware()) // Keep audit log for all requests

	// Public routes
	public := router.Group("/api/v1")
	{
		public.GET("/health", handlers.HealthCheckHandler) // Made public
		authHandler := handlers.NewAuthHandler()
		public.POST("/auth/register", authHandler.Register)
		public.POST("/auth/login", authHandler.Login)
	}

	// Authenticated routes
	api := router.Group("/api/v1")
	api.Use(middleware.AuthMiddleware())
	api.Use(middleware.RateLimitMiddleware())
	api.Use(middleware.SanitizeMiddleware())
	{
		authHandler := handlers.NewAuthHandler()
		api.GET("/auth/profile", authHandler.GetProfile)

		// Employee routes
		employees := api.Group("/employees")
		employees.Use(middleware.RequireManagerOrAdmin())
		{
			employeeHandler := handlers.NewEmployeeHandler()
			employees.POST("", employeeHandler.Create)
			employees.GET("", employeeHandler.List)
			employees.GET("/:id", employeeHandler.Get)
			employees.PUT("/:id", employeeHandler.Update)
			employees.DELETE("/:id", employeeHandler.Delete)
		}

		// Company routes (Admin only)
		companies := api.Group("/companies")
		companies.Use(middleware.RequireAdmin())
		{
			companyHandler := handlers.NewCompanyHandler()
			companies.POST("", companyHandler.Create)
			companies.GET("", companyHandler.List)
			companies.GET("/:id", companyHandler.Get)
			companies.PUT("/:id", companyHandler.Update)
			companies.DELETE("/:id", companyHandler.Delete)
		}

		// Department routes (Manager or Admin)
		departments := api.Group("/departments")
		departments.Use(middleware.RequireManagerOrAdmin())
		{
			departmentHandler := handlers.NewDepartmentHandler()
			departments.POST("", departmentHandler.Create)
			departments.GET("", departmentHandler.List)
			departments.GET("/:id", departmentHandler.Get)
			departments.PUT("/:id", departmentHandler.Update)
			departments.DELETE("/:id", departmentHandler.Delete)
		}

		// Audit log routes (Admin only)
		audit := api.Group("/audit")
		audit.Use(middleware.RequireAdmin())
		{
			auditHandler := handlers.NewAuditHandler()
			audit.GET("", auditHandler.List)
			audit.GET("/:id", auditHandler.Get)
		}
	}

	return router
}

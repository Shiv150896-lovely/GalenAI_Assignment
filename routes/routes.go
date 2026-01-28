package routes

import (
	"galenai-assignment/handler"
	"galenai-assignment/middleware"
	"galenai-assignment/repository"
	"galenai-assignment/service"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// Initialize repositories
	userRepo := repository.NewUserRepository()
	employeeRepo := repository.NewEmployeeRepository()

	// Initialize services
	authService := service.NewAuthService(userRepo)
	employeeService := service.NewEmployeeService(employeeRepo)
	salaryService := service.NewSalaryService(employeeRepo)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService)
	employeeHandler := handler.NewEmployeeHandler(employeeService)
	salaryHandler := handler.NewSalaryHandler(salaryService)

	// API v1 routes
	v1 := r.Group("/api/v1")
	{
		// Public routes (no authentication required)
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// Protected routes (authentication required)
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware())
		{
			// Employee CRUD operations
			employees := protected.Group("/employees")
			{
				employees.POST("", employeeHandler.CreateEmployee)
				employees.GET("", employeeHandler.GetAllEmployees)
				employees.GET("/:id", employeeHandler.GetEmployeeByID)
				employees.PUT("/:id", employeeHandler.UpdateEmployee)
				employees.DELETE("/:id", employeeHandler.DeleteEmployee)
				employees.GET("/:id/salary/calculate", salaryHandler.CalculateNetSalary)
			}

			// Salary metrics
			salary := protected.Group("/salary/metrics")
			{
				salary.GET("/country/:country", salaryHandler.GetCountrySalaryMetrics)
				salary.GET("/job-title/:jobTitle", salaryHandler.GetJobTitleSalaryMetrics)
			}
		}
	}
}

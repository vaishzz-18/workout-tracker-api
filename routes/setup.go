package routes

import (
	"workout-tracker/middleware"

	"github.com/gin-gonic/gin"

	_ "workout-tracker/docs" // Ignore this initial error, swag init will create it

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// SetupRoutes configures all middleware and registers endpoints
func SetupRoutes(r *gin.Engine) {
	// Apply Global Middleware
	r.Use(middleware.GlobalErrorHandler())
	r.Use(middleware.RequestLogger())
	r.Use(middleware.CORS())

	// Swagger documentation endpoint
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Health Check / Ping
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "success", "message": "pong"})
	})

	// Register modular route groups
	UserRoutes(r)
	WorkoutRoutes(r)
	ProgressRoutes(r)
}

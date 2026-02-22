package routes

import (
	"github.com/gin-gonic/gin"
	"workout-tracker/controllers"
)

func UserRoutes(router *gin.Engine) {
	userGroup := router.Group("/api/users")
	{
		userGroup.POST("/", controllers.CreateUser)
		userGroup.GET("/:id", controllers.GetUser)
	}
}

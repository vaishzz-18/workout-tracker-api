package routes

import (
	"github.com/gin-gonic/gin"
	"workout-tracker/controllers"
)

func ProgressRoutes(router *gin.Engine) {
	progressGroup := router.Group("/api/progress")
	{
		progressGroup.GET("/streak/:user_id", controllers.GetUserStreak)
		progressGroup.GET("/stats/:user_id", controllers.GetProgressStats)
		progressGroup.GET("/leaderboard", controllers.GetLeaderboard)
	}
}

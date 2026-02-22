package routes

import (
	"github.com/gin-gonic/gin"
	"workout-tracker/controllers"
)

func WorkoutRoutes(router *gin.Engine) {
	workoutGroup := router.Group("/api/workouts")
	{
		workoutGroup.POST("/", controllers.CreateWorkout)
		workoutGroup.GET("/user/:user_id", controllers.GetUserWorkouts)
		workoutGroup.DELETE("/:id", controllers.DeleteWorkout)
	}
}

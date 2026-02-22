package controllers

import (
	"net/http"
	"time"

	"workout-tracker/config"
	"workout-tracker/models"
	"workout-tracker/utils"

	"github.com/gin-gonic/gin"
)

type CreateWorkoutInput struct {
	UserID   uint    `json:"user_id" binding:"required"`
	Type     string  `json:"type" binding:"required"`
	Duration int     `json:"duration" binding:"required"`
	Distance float64 `json:"distance"`
	Date     string  `json:"date" binding:"required"` // Format: YYYY-MM-DD
	Calories int     `json:"calories"`
	Notes    string  `json:"notes"`
}

func CreateWorkout(c *gin.Context) {
	var input CreateWorkoutInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	parsedDate, err := time.Parse("2006-01-02", input.Date)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid date format, use YYYY-MM-DD")
		return
	}

	workout := models.Workout{
		UserID:   input.UserID,
		Type:     input.Type,
		Duration: input.Duration,
		Distance: input.Distance,
		Date:     parsedDate,
		Calories: input.Calories,
		Notes:    input.Notes,
	}

	if err := config.DB.Create(&workout).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create workout")
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Workout successfully created", workout)
}

func GetUserWorkouts(c *gin.Context) {
	userId := c.Param("user_id")
	var workouts []models.Workout

	if err := config.DB.Where("user_id = ?", userId).Order("date desc").Find(&workouts).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch workouts")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Workouts retrieved successfully", workouts)
}

func DeleteWorkout(c *gin.Context) {
	workoutId := c.Param("id")

	if err := config.DB.Delete(&models.Workout{}, workoutId).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete workout")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Workout deleted successfully", nil)
}

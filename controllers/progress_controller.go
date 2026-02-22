package controllers

import (
	"net/http"
	"time"

	"workout-tracker/config"
	"workout-tracker/models"
	"workout-tracker/services"
	"workout-tracker/utils"

	"github.com/gin-gonic/gin"
)

func GetUserStreak(c *gin.Context) {
	userId := c.Param("user_id")

	var workouts []models.Workout
	if err := config.DB.Where("user_id = ? AND deleted_at IS NULL", userId).Select("date").Find(&workouts).Error; err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to fetch workouts")
		return
	}

	var dates []time.Time
	for _, w := range workouts {
		dates = append(dates, w.Date)
	}

	streak := services.CalculateStreak(dates)
	utils.SuccessResponse(c, http.StatusOK, "Streak fetched successfully", gin.H{"current_streak": streak})
}

// Time-Series Aggregation (Progress over time)
func GetProgressStats(c *gin.Context) {
	userId := c.Param("user_id")

	type AggregatedStats struct {
		TotalWorkouts int     `json:"total_workouts"`
		TotalDistance float64 `json:"total_distance"`
		TotalDuration int     `json:"total_duration"`
		TotalCalories int     `json:"total_calories"`
	}

	var stats AggregatedStats
	config.DB.Model(&models.Workout{}).
		Where("user_id = ? AND deleted_at IS NULL", userId).
		Select("count(id) as total_workouts, sum(distance) as total_distance, sum(duration) as total_duration, sum(calories) as total_calories").
		Scan(&stats)

	utils.SuccessResponse(c, http.StatusOK, "Stats fetched successfully", stats)
}

// Leaderboard Computation
func GetLeaderboard(c *gin.Context) {
	type LeaderboardEntry struct {
		UserID        uint   `json:"user_id"`
		Username      string `json:"username"`
		TotalWorkouts int    `json:"total_workouts"`
	}

	var leaderboard []LeaderboardEntry

	config.DB.Table("workouts").
		Select("workouts.user_id, users.username, COUNT(workouts.id) as total_workouts").
		Joins("JOIN users ON users.id = workouts.user_id").
		Where("workouts.deleted_at IS NULL").
		Group("workouts.user_id").
		Order("total_workouts DESC").
		Limit(10).
		Scan(&leaderboard)

	utils.SuccessResponse(c, http.StatusOK, "Leaderboard fetched successfully", leaderboard)
}

package main

import (
	"log"

	"workout-tracker/config"
	"workout-tracker/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

// @title Workout Tracker API
// @version 1.0
// @description Advanced REST API for fitness tracking, time-series aggregations, streaks, and leaderboards.
// @host localhost:8080
// @BasePath /api
func main() {
	// Load .env file if exists
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, relying on environment variables.")
	}

	// Initialize database
	config.ConnectDB()

	// Initialize Gin router
	r := gin.New() // Use New instead of Default to avoid duplicate loggers

	// Setup all routes and middleware
	routes.SetupRoutes(r)

	log.Println("Starting server on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

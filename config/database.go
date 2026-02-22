package config

import (
	"log"
	"os"

	"workout-tracker/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

// ConnectDB initializes the database connection and runs migrations
func ConnectDB() {
	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "fitness_tracker.db"
	}

	database, err := gorm.Open(sqlite.Open(dbName), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	err = database.AutoMigrate(&models.User{}, &models.Workout{}, &models.Achievement{})
	if err != nil {
		log.Fatal("Failed to run database migrations:", err)
	}

	DB = database
	log.Println("Database connection established")
}

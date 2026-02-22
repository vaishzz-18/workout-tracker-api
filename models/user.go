package models

import (
	"time"
)

// User represents a fitness app user
type User struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Username  string    `gorm:"uniqueIndex;not null" json:"username"`
	Email     string    `gorm:"uniqueIndex;not null" json:"email"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relationships
	Workouts     []Workout     `gorm:"foreignKey:UserID" json:"workouts"`
	Achievements []Achievement `gorm:"foreignKey:UserID" json:"achievements"`
}

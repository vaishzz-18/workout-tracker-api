package models

import (
	"time"
)

// Achievement represents badges or milestones a user has reached
type Achievement struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"not null" json:"user_id"`
	Title       string    `gorm:"not null" json:"title"` // e.g., "7-Day Streak", "Marathon Runner"
	Description string    `json:"description"`
	DateEarned  time.Time `json:"date_earned"`
	Type        string    `json:"type"` // e.g., "streak", "distance", "workout_count"
}

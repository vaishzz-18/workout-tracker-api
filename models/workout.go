package models

import (
	"time"

	"gorm.io/gorm"
)

// Workout represents a tracked exercise session
type Workout struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    uint           `gorm:"not null" json:"user_id"`
	Type      string         `gorm:"not null" json:"type"` // e.g., "Run", "Lift", "Cycle"
	Duration  int            `json:"duration"`             // Duration in minutes
	Distance  float64        `json:"distance"`             // Distance in km or miles (if applicable)
	Date      time.Time      `gorm:"not null;index" json:"date"`
	Calories  int            `json:"calories"`
	Notes     string         `json:"notes"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

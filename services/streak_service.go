package services

import (
	"sort"
	"time"
)

// CalculateStreak calculates the number of consecutive days a user has worked out
func CalculateStreak(workoutDates []time.Time) int {
	if len(workoutDates) == 0 {
		return 0
	}

	// Group by unique dates (ignore time of day)
	uniqueDatesMap := make(map[string]time.Time)
	for _, dt := range workoutDates {
		dateOnly := dt.Format("2006-01-02")
		uniqueDatesMap[dateOnly] = dt
	}

	var uniqueDates []time.Time
	for _, dt := range uniqueDatesMap {
		uniqueDates = append(uniqueDates, dt)
	}

	// Sort dates descending (newest first)
	sort.Slice(uniqueDates, func(i, j int) bool {
		return uniqueDates[i].After(uniqueDates[j])
	})

	streak := 0
	todayDateStr := time.Now().Format("2006-01-02")
	yesterdayDateStr := time.Now().AddDate(0, 0, -1).Format("2006-01-02")

	// Check if the most recent workout was today or yesterday to even have an active streak
	firstWorkoutDateStr := uniqueDates[0].Format("2006-01-02")
	if firstWorkoutDateStr != todayDateStr && firstWorkoutDateStr != yesterdayDateStr {
		return 0 // Streak is broken
	}

	currentCheckDate := uniqueDates[0]
	for i := 0; i < len(uniqueDates); i++ {
		dateStr := uniqueDates[i].Format("2006-01-02")
		expectedDateStr := currentCheckDate.Format("2006-01-02")

		if dateStr == expectedDateStr {
			streak++
			currentCheckDate = currentCheckDate.AddDate(0, 0, -1)
		} else {
			break
		}
	}

	return streak
}

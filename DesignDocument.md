# Design Document: Workout & Fitness Tracker

## 1. Architecture Overview
The application is built using a modern 3-tier architecture:
1. **Controllers (Presentation Layer):** Handlers using the Gin Web Framework. They parse HTTP requests, route data, and format JSON responses.
2. **Services (Business Logic Layer):** Houses the complex algorithms. For example, the streak calculation is isolated here to keep the controllers thin and easily testable.
3. **Data Access Layer / Models:** Interacts with the SQLite database using Gorm, defining the structure of the data.

## 2. Database Schema Design (Optimized for Time-Series)
- **Users Table:** Stores user profile data. `Username` and `Email` are indexed for fast lookups.
- **Workouts Table:** Stores event-based time-series data. 
  - **Optimization:** The `Date` column is strictly indexed (`gorm:"index"`). This drastically improves query performance when sorting workouts chronologically or grouping by dates for time-series aggregation.
- **Achievements Table:** Stores badges or milestones earned by users.

## 3. Streak Calculation Algorithm
The streak algorithm relies on accurately parsing consecutive chronological event dates:
1. **Deduplication**: Workouts are grouped by unique `YYYY-MM-DD` dates since multiple workouts in one day only count as "1" for a daily streak.
2. **Sorting**: The unique dates are sorted in descending order (newest first).
3. **Validation**: It checks if the most recent workout is today or yesterday. If it's older, the streak is 0.
4. **Iteration**: It steps backwards day-by-day (`currentDate.AddDate(0, 0, -1)`), cleanly breaking the loop as soon as a chronological gap is found.

## 4. Aggregations & Leaderboards
Instead of loading thousands of rows into server memory to compute stats, we utilize SQL `COUNT` and `SUM` aggregation functions directly through Gorm. 
- The Leaderboard uses an SQL `JOIN` grouping by User ID and `ORDER BY COUNT(*)` limiting to the top 10.

# Workout & Fitness Tracker API

A production-quality REST API built in Go (Golang) for tracking workouts, aggregating time-series training data, and calculating advanced fitness metrics like daily streaks and leaderboards.

---

## Architecture & Features

Build a robust REST API tailored for fitness tracking. The system is designed to handle:

- **User Management**: Fast and secure user registration.
- **Workout Logging**: Granular tracking of daily exercises (duration, distance, calories).
- **Time-Series Aggregation**: Query total progress directly from the API.
- **Streak Calculus**: An algorithm that computes the consecutive days a user has logged a workout.
- **Global Leaderboards**: Advanced SQL grouping and sorting to rank top athletes dynamically.
- **Interactive UI**: A sleek, dark-themed HTML/JS frontend powered by Chart.js.

The core challenge is implementing reliable, high-performance database aggregations while maintaining a clean, easily extensible codebase structure.

---

## Tech Stack

| Layer | Technology |
|---|---|
| Language | Go 1.21+ |
| Web Framework | Gin-Gonic |
| ORM | GORM |
| Database | SQLite (file-based, zero config, pure Go `glebarez/sqlite`) |
| API Docs | Swagger (Swaggo) |
| Frontend | Vanilla JS, HTML5, CSS3, Chart.js |

---

## Novelty Features

1. **Standardized JSON Responses** — Every API endpoint returns a predictable `{"status": "success", "message": "...", "data": ...}` wrapper.
2. **Structured Logging Middleware** — Custom console logging prints request latency, method, path, and HTTP status elegantly.
3. **Panic Recovery Middleware** — The server catches runtime errors and returns a clean 500 JSON response instead of crashing.
4. **Environment Configuration Layer** — Database connections are extracted securely into their own module.
5. **Interactive Swagger Docs** — Auto-generated API documentation available right in your browser.
6. **Soft-Delete Aggregation Guards** — Time-series database queries are bulletproofed against deleted rows seamlessly.

---

## Getting Started

### Prerequisites
- Go 1.21 or higher
- No database installation required — SQLite file is created automatically.

### 1. Clone and Run

```bash
git clone <your-github-repo-url>
cd "GOlang project"
go mod tidy
go run main.go
```

You will see this output when the server starts:

```
2026/02/22 11:35:25 No .env file found, relying on environment variables.
2026/02/22 11:35:25 Database connection established
2026/02/22 11:35:25 Starting server on :8080
```

### 2. Verify the Server is Running

```bash
curl http://localhost:8080/ping
```

**Response:**
```json
{
  "message": "pong",
  "status": "success"
}
```

### 3. Open the Frontend UI
Double-click `frontend/index.html` in your file explorer to open the fully integrated FitTrack Dashboard!

### 4. Open Swagger Documentation
Navigate your browser to `http://localhost:8080/swagger/index.html` to see the complete, interactive API playground.

---

## Project Structure

```
GOlang project/
├── main.go                    # Entry point
├── config/database.go         # DB initialization
├── models/
│   ├── user.go                # User database schema
│   ├── workout.go             # Workout database schema
│   └── achievement.go         # Extensible achievement framework
├── middleware/
│   ├── cors.go                # API route access controls
│   ├── error_handler.go       # Global panic recovery
│   └── logger.go              # Structured HTTP logging
├── routes/
│   ├── setup.go               # Hub for all middleware + API groups
│   ├── user_routes.go         # User routing group
│   ├── workout_routes.go      # Workout routing group
│   └── progress_routes.go     # Analytics routing group
├── controllers/
│   ├── user_controller.go     # User-resource validation and handling
│   ├── workout_controller.go  # Workout-resource mapping
│   └── progress_controller.go # Raw SQL endpoints & aggregations
├── services/
│   └── streak_service.go      # Abstracted streak calculus algorithm
├── utils/
│   └── response.go            # Consistent JSON response formatter
├── frontend/                  # Responsive Javascript/HTML UI
└── docs/                      # Swagger configuration
```

---

## Example API Calls

### 1. Register a User

```bash
curl -X POST http://localhost:8080/api/users/ \
  -H "Content-Type: application/json" \
  -d '{
    "username": "ironman",
    "email": "tony@stark.com",
    "name": "Tony Stark"
  }'
```

**Response:**
```json
{
  "status": "success",
  "message": "User created successfully",
  "data": {
    "id": 1,
    "username": "ironman",
    "email": "tony@stark.com",
    "name": "Tony Stark"
  }
}
```

---

### 2. Log a Workout

```bash
curl -X POST http://localhost:8080/api/workouts/ \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "type": "Running",
    "duration": 45,
    "distance": 5.2,
    "date": "2024-03-10",
    "calories": 400
  }'
```

**Response:**
```json
{
  "status": "success",
  "message": "Workout successfully created",
  "data": {
    "id": 1,
    "user_id": 1,
    "type": "Running",
    "duration": 45,
    "distance": 5.2,
    "calories": 400
  }
}
```

---

### 3. Get Advanced Progress Stats

```bash
curl http://localhost:8080/api/progress/stats/1
```

**Response:**
```json
{
  "status": "success",
  "message": "Stats fetched successfully",
  "data": {
    "total_workouts": 1,
    "total_distance": 5.2,
    "total_duration": 45,
    "total_calories": 400
  }
}
```

---

## Built For
This project was developed as a comprehensive Capstone Project to master Go, RESTful principles, and modern web application development.

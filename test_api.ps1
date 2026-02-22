Write-Host "`n--- 1. Creating a User ---"
try {
    $user = Invoke-RestMethod -Uri "http://localhost:8080/api/users/" -Method Post -ContentType "application/json" -Body '{"username": "johndoe", "email": "john@example.com", "name": "John Doe"}'
    $user | ConvertTo-Json -Depth 5
} catch {
    Write-Host "Failed to create user (might already exist)."
}

Write-Host "`n--- 2. Logging Workout (Yesterday's Date) ---"
try {
    $workout1 = Invoke-RestMethod -Uri "http://localhost:8080/api/workouts/" -Method Post -ContentType "application/json" -Body '{"user_id": 1, "type": "Lift", "duration": 60, "distance": 0, "date": "2026-02-21", "calories": 300}'
    $workout1 | ConvertTo-Json -Depth 5
} catch {
    Write-Host "Failed to log workout."
}


Write-Host "`n--- 3. Logging Workout (Today's Date) ---"
try {
    $workout2 = Invoke-RestMethod -Uri "http://localhost:8080/api/workouts/" -Method Post -ContentType "application/json" -Body '{"user_id": 1, "type": "Run", "duration": 45, "distance": 5.2, "date": "2026-02-22", "calories": 400}'
    $workout2 | ConvertTo-Json -Depth 5
} catch {
    Write-Host "Failed to log workout."
}

Write-Host "`n--- 4. Checking Aggregate Stats ---"
$stats = Invoke-RestMethod -Uri "http://localhost:8080/api/progress/stats/1" -Method Get
$stats | ConvertTo-Json -Depth 5

Write-Host "`n--- 5. Checking Streak ---"
$streak = Invoke-RestMethod -Uri "http://localhost:8080/api/progress/streak/1" -Method Get
$streak | ConvertTo-Json -Depth 5

Write-Host "`n--- 6. Checking Leaderboard ---"
$leaderboard = Invoke-RestMethod -Uri "http://localhost:8080/api/progress/leaderboard" -Method Get
$leaderboard | ConvertTo-Json -Depth 5

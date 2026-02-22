# AI Prompts Used

This document is included as per the assignment guidelines to ensure transparency regarding the use of AI assistance during the development of this project:

1. **Prompt 1 (Project Architecture):** "I need to build a Workout & Fitness Tracker API in Go using Gin and Gorm. Can you help me set up the initial base project structure, including the `go mod init`, basic `main.go`, and database connection using `sqlite`?"
2. **Prompt 2 (Schema Design):** "What should the Gorm struct models look like for a User, Workout, and Achievement? Keep in mind the problem states I need to handle time-series data efficiently, so ensure the Date field in the Workout is indexed."
3. **Prompt 3 (Controller Logic):** "Help me write the CRUD controllers for User and Workouts. Users should have a Post and Get method. Workouts need a Post, Get (by user), and Delete."
4. **Prompt 4 (Advanced Algorithms):** "I need an algorithm in Go that calculates a 'workout streak' (consecutive days hit) given a slice of Time objects. If the user worked out today and yesterday, that's a streak of 2. If they worked out twice today, that's still just 1 day."
5. **Prompt 5 (SQL Aggregation):** "How do I write a query in Gorm to get a leaderboard? It needs to join the Users and Workouts table, count the total workouts per user, order descending, and return the top 10."

const API_BASE = "http://localhost:8080/api";
const USER_ID = 1; // Default test user

// DOM Elements
const streakValue = document.getElementById("streakValue");
const totalWorkouts = document.getElementById("totalWorkouts");
const totalDuration = document.getElementById("totalDuration");
const totalCalories = document.getElementById("totalCalories");
const workoutList = document.getElementById("workoutList");
const leaderboardList = document.getElementById("leaderboardList");

// Modal Elements
const modal = document.getElementById("addWorkoutModal");
const form = document.getElementById("workoutForm");

// Chart Instance
let activityChart;

// Tab Switching Logic
function switchTab(tabId) {
    // Hide all views
    document.querySelectorAll('.view-section').forEach(el => el.style.display = 'none');
    // Remove active class from all links
    document.querySelectorAll('.nav-link').forEach(el => el.classList.remove('active'));

    // Show selected view
    document.getElementById(tabId + 'View').style.display = 'block';

    // Update active link styling
    const activeLink = document.querySelector(`.nav-link[onclick="switchTab('${tabId}')"]`);
    if (activeLink) activeLink.classList.add('active');

    // Update Page Title
    const titleMap = {
        'dashboard': 'Overview',
        'workouts': 'Workout History',
        'leaderboard': 'Top Athletes Rankings'
    };
    document.getElementById('pageTitle').innerText = titleMap[tabId];
}

// Initialize Dashboard
document.addEventListener("DOMContentLoaded", () => {
    // Set default date to today
    document.getElementById("workoutDate").valueAsDate = new Date();

    // Fetch data
    fetchDashboardData();
});

async function fetchDashboardData() {
    try {
        await Promise.all([
            loadStats(),
            loadStreak(),
            loadLeaderboard(),
            loadWorkouts()
        ]);
    } catch (error) {
        console.error("Error loading dashboard data:", error);
    }
}

async function loadStats() {
    const res = await fetch(`${API_BASE}/progress/stats/${USER_ID}`);
    const json = await res.json();
    if (json.data) {
        totalWorkouts.innerText = json.data.total_workouts || 0;
        totalDuration.innerHTML = `${json.data.total_duration || 0} <span class="unit">Mins</span>`;
        totalCalories.innerHTML = `${json.data.total_calories || 0} <span class="unit">kcal</span>`;
    }
}

async function loadStreak() {
    const res = await fetch(`${API_BASE}/progress/streak/${USER_ID}`);
    const json = await res.json();
    if (json.data) {
        streakValue.innerHTML = `${json.data.current_streak} <span class="unit">Days</span>`;
    }
}

async function loadLeaderboard() {
    const res = await fetch(`${API_BASE}/progress/leaderboard`);
    const json = await res.json();
    leaderboardList.innerHTML = "";

    if (json.data) {
        json.data.forEach((user, index) => {
            const li = document.createElement("li");
            li.className = "lb-item";
            li.innerHTML = `
                <div class="lb-user">
                    <span class="rank">#${index + 1}</span>
                    <span class="name">${user.username}</span>
                </div>
                <div class="lb-score">${user.total_workouts} workouts</div>
            `;
            leaderboardList.appendChild(li);
        });
    }
}

async function loadWorkouts() {
    const res = await fetch(`${API_BASE}/workouts/user/${USER_ID}`);
    const json = await res.json();
    workoutList.innerHTML = "";

    if (json.data) {
        drawChart(json.data);

        json.data.forEach(w => {
            const tr = document.createElement("tr");

            // Format Badge type
            let badgeClass = "other";
            const type = w.type.toLowerCase();
            if (type.includes("run") || type.includes("walk")) badgeClass = "run";
            else if (type.includes("lift") || type.includes("weight")) badgeClass = "lift";
            else if (type.includes("cycle")) badgeClass = "cycle";

            tr.innerHTML = `
                <td><span class="badge ${badgeClass}">${w.type}</span></td>
                <td>${new Date(w.date).toLocaleDateString()}</td>
                <td>${w.duration} min</td>
                <td>${w.distance ? w.distance + ' km' : '-'}</td>
                <td>${w.calories} kcal</td>
                <td><button class="btn-delete" onclick="deleteWorkout(${w.id})">Delete</button></td>
            `;
            workoutList.appendChild(tr);
        });
    }
}

async function deleteWorkout(id) {
    if (!confirm("Delete this workout?")) return;

    try {
        await fetch(`${API_BASE}/workouts/${id}`, { method: "DELETE" });
        fetchDashboardData();
    } catch (err) {
        alert("Failed to delete workout");
    }
}

// Chart.js Setup
function drawChart(workouts) {
    const ctx = document.getElementById('activityChart').getContext('2d');

    // Quick grouping by date (last 7 days logic could go here)
    // For simplicity, we just extract top recent dates and sum durations
    const dateMap = {};
    workouts.slice().reverse().forEach(w => { // reverse for chronological order
        const d = new Date(w.date).toLocaleDateString(undefined, { month: 'short', day: 'numeric' });
        dateMap[d] = (dateMap[d] || 0) + w.duration;
    });

    const labels = Object.keys(dateMap);
    const data = Object.values(dateMap);

    if (activityChart) activityChart.destroy();

    activityChart = new Chart(ctx, {
        type: 'line',
        data: {
            labels: labels,
            datasets: [{
                label: 'Duration (mins)',
                data: data,
                borderColor: '#8b5cf6',
                backgroundColor: 'rgba(139, 92, 246, 0.2)',
                borderWidth: 3,
                tension: 0.4,
                fill: true,
                pointBackgroundColor: '#ec4899',
                pointBorderColor: '#fff',
                pointRadius: 5
            }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
                legend: { display: false }
            },
            scales: {
                y: { beginAtZero: true, grid: { color: 'rgba(255,255,255,0.05)' }, ticks: { color: '#94a3b8' } },
                x: { grid: { display: false }, ticks: { color: '#94a3b8' } }
            }
        }
    });
}

// Modal Handling
function openLogModal() {
    modal.classList.add("active");
}
function closeModal() {
    modal.classList.remove("active");
    form.reset();
    document.getElementById("workoutDate").valueAsDate = new Date();
}

// Form Submission
async function submitWorkout(e) {
    e.preventDefault();

    const payload = {
        user_id: USER_ID,
        type: document.getElementById("workoutType").value,
        date: document.getElementById("workoutDate").value, // YYYY-MM-DD
        duration: parseInt(document.getElementById("workoutDuration").value),
        distance: parseFloat(document.getElementById("workoutDistance").value) || 0,
        calories: parseInt(document.getElementById("workoutCalories").value) || 0
    };

    try {
        const res = await fetch(`${API_BASE}/workouts/`, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify(payload)
        });

        if (res.ok) {
            closeModal();
            fetchDashboardData();
        } else {
            const data = await res.json();
            alert("Error: " + data.error);
        }
    } catch (err) {
        console.error("Submission error", err);
    }
}

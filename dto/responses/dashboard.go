package responses

type DashboardResponse struct {
	Finance  FinanceDashboard  `json:"finance"`
	Habits   HabitsDashboard   `json:"habits"`
	Tasks    TasksDashboard    `json:"tasks"`
	Schedule ScheduleDashboard `json:"schedule"`
	Dispatch DispatchDashboard `json:"dispatch"`
}

type FinanceDashboard struct {
	Balance        float64 `json:"balance"`
	Income         float64 `json:"income"`
	Expense        float64 `json:"expense"`
	Saving         float64 `json:"saving"`
	TodayExpense   float64 `json:"today_expense"`
	DailyAverage   float64 `json:"daily_average"`
	SafeToSpend    float64 `json:"safe_to_spend"`
	TodayRemaining float64 `json:"today_remaining"`
	DaysRemaining  int     `json:"days_remaining"`
}

type HabitsDashboard struct {
	CompletedToday int `json:"completed_today"`
	TotalToday     int `json:"total_today"`
	CurrentStreak  int `json:"current_streak"`
	LongestStreak  int `json:"longest_streak"`
	CompletionRate int `json:"completion_rate"`
	CompletedDays  int `json:"completed_days"`
}

type TasksDashboard struct {
	CompletedToday int `json:"completed_today"`
	TotalToday     int `json:"total_today"`
	CompletionRate int `json:"completion_rate"`
	Overdue        int `json:"overdue"`
}

type ScheduleDashboard struct {
	TodayEvents int    `json:"today_events"`
	NextEvent   string `json:"next_event"`
	NextTime    string `json:"next_time"`
}

// DispatchDashboard adalah ringkasan aksi harian (Daily Dispatch) yang
// ditampilkan di Home agar user langsung tahu apa yang perlu dilakukan.
type DispatchDashboard struct {
	Message       string `json:"message"`
	PendingHabits int    `json:"pending_habits"`
	PendingTasks  int    `json:"pending_tasks"`
	OverdueTasks  int    `json:"overdue_tasks"`
	NextEvent     string `json:"next_event"`
	NextTime      string `json:"next_time"`
}

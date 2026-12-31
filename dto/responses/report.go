package responses

type ReportResponse struct {
	Period        string                      `json:"period"`
	StartDate     string                      `json:"start_date"`
	EndDate       string                      `json:"end_date"`
	Finance       ReportFinance               `json:"finance"`
	Habits        ReportHabits                `json:"habits"`
	Tasks         ReportTasks                 `json:"tasks"`
	TopCategories []CategoryAnalyticsResponse `json:"top_categories"`
	Insights      []string                    `json:"insights"`
	HasData       bool                        `json:"has_data"`
}

type ReportFinance struct {
	Income               float64 `json:"income"`
	Expense              float64 `json:"expense"`
	Net                  float64 `json:"net"`
	PreviousIncome       float64 `json:"previous_income"`
	PreviousExpense      float64 `json:"previous_expense"`
	ExpenseChangePercent float64 `json:"expense_change_percent"`
	SavingsRate          int     `json:"savings_rate"`
}

type ReportHabits struct {
	Completed      int `json:"completed"`
	Total          int `json:"total"`
	CompletionRate int `json:"completion_rate"`
	CurrentStreak  int `json:"current_streak"`
}

type ReportTasks struct {
	Completed      int `json:"completed"`
	Created        int `json:"created"`
	CompletionRate int `json:"completion_rate"`
}

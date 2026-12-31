package responses

type RecurringTransactionResponse struct {
	ID          string                `json:"id"`
	Category    *CategoryMiniResponse `json:"category,omitempty"`
	Amount      float64               `json:"amount"`
	Type        string                `json:"type"`
	Description string                `json:"description"`
	Frequency   string                `json:"frequency"`
	NextDate    string                `json:"next_date"`
	LastRunDate *string               `json:"last_run_date"`
	IsActive    bool                  `json:"is_active"`
	DaysUntil   int                   `json:"days_until"`
	CreatedAt   string                `json:"created_at"`
	UpdatedAt   string                `json:"updated_at"`
}

type BudgetResponse struct {
	ID         string                `json:"id"`
	Category   *CategoryMiniResponse `json:"category,omitempty"`
	Amount     float64               `json:"amount"`
	Spent      float64               `json:"spent"`
	Remaining  float64               `json:"remaining"`
	Percentage int                   `json:"percentage"`
	IsOver     bool                  `json:"is_over"`
	CreatedAt  string                `json:"created_at"`
	UpdatedAt  string                `json:"updated_at"`
}

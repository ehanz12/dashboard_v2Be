package requests

type CreateRecurringRequest struct {
	CategoryID  *string `json:"category_id"`
	Amount      float64 `json:"amount"`
	Type        string  `json:"type"`
	Description string  `json:"description"`
	Frequency   string  `json:"frequency"`
	StartDate   string  `json:"start_date"`
}

type UpdateRecurringRequest struct {
	CategoryID  *string  `json:"category_id"`
	Amount      *float64 `json:"amount"`
	Type        *string  `json:"type"`
	Description *string  `json:"description"`
	Frequency   *string  `json:"frequency"`
	NextDate    *string  `json:"next_date"`
	IsActive    *bool    `json:"is_active"`
}

type CreateBudgetRequest struct {
	CategoryID *string `json:"category_id"`
	Amount     float64 `json:"amount"`
}

type UpdateBudgetRequest struct {
	CategoryID *string  `json:"category_id"`
	Amount     *float64 `json:"amount"`
}

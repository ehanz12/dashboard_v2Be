package responses

type GoalResponse struct {
	ID              string  `json:"id"`
	Title           string  `json:"title"`
	Description     string  `json:"description"`
	TargetAmount    float64 `json:"target_amount"`
	CurrentAmount   float64 `json:"current_amount"`
	RemainingAmount float64 `json:"remaining_amount"`
	Progress        int     `json:"progress"`
	Deadline        *string `json:"deadline"`
	DaysLeft        *int    `json:"days_left"`
	IsCompleted     bool    `json:"is_completed"`
	IsOverdue       bool    `json:"is_overdue"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}

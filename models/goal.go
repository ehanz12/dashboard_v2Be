package models

import "time"

type Goal struct {
	BaseModel
	UserID        string
	Title         string
	Description   string
	TargetAmount  float64
	CurrentAmount float64
	Deadline      *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

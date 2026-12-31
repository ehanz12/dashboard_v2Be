package models

import "time"

type RecurringTransaction struct {
	BaseModel
	UserID      string
	CategoryID  *string
	Amount      float64
	Type        string
	Description string
	Frequency   string
	NextDate    time.Time
	AnchorDay   int
	LastRunDate *time.Time
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time

	Category *Categories `gorm:"foreignKey:CategoryID;references:ID"`
}

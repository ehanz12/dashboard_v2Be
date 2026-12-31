package models

import "time"

type Budget struct {
	BaseModel
	UserID     string
	CategoryID *string
	Amount     float64
	CreatedAt  time.Time
	UpdatedAt  time.Time

	Category *Categories `gorm:"foreignKey:CategoryID;references:ID"`
}

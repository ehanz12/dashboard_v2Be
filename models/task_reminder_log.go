package models

import "time"

type TaskReminderLog struct {
	BaseModel
	TaskID       string     `gorm:"type:char(36);not null;uniqueIndex:idx_task_reminder_date"`
	UserID       string     `gorm:"type:char(36);not null"`
	ReminderDate string     `gorm:"type:date;not null;uniqueIndex:idx_task_reminder_date"`
	DueDate      string     `gorm:"type:date;not null"`
	DaysLeft     int        `gorm:"not null"`
	Status       string     `gorm:"type:varchar(20);not null;default:'sent'"`
	Attempts     int        `gorm:"not null;default:1"`
	DevicesSent  int        `gorm:"not null;default:0"`
	ErrorMessage string     `gorm:"type:text"`
	SentAt       *time.Time `gorm:"default:null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

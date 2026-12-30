package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost           string
	DBPort           string
	DBUser           string
	DBPassword       string
	DBName           string
	JWTSecret        string
	Port             string
	TaskReminderTime string
}

var AppConfig *Config

func LoadEnv() {
	//load env
	if err := godotenv.Load(); err != nil {
		panic("Failed to load .env file")
	}

	taskReminderTime := os.Getenv("TASK_REMINDER_TIME")
	if taskReminderTime == "" {
		taskReminderTime = "08:00"
	}

	AppConfig = &Config{
		DBHost:           os.Getenv("DB_HOST"),
		DBPort:           os.Getenv("DB_PORT"),
		DBUser:           os.Getenv("DB_USER"),
		DBPassword:       os.Getenv("DB_PASSWORD"),
		DBName:           os.Getenv("DB_NAME"),
		JWTSecret:        os.Getenv("JWT_SECRET"),
		Port:             os.Getenv("PORT"),
		TaskReminderTime: taskReminderTime,
	}
}

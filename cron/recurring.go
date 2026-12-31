package cron

import (
	"be_dashboard/services"
	"log"
)

func CheckRecurringTransactions() {
	if err := services.RunRecurringTransactions(); err != nil {
		log.Println("Failed run recurring transactions:", err)
	}
}

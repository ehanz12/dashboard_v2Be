package services

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"be_dashboard/config"
	"be_dashboard/database"
	"be_dashboard/models"
	"be_dashboard/utils"

	"firebase.google.com/go/v4/messaging"
)

const (
	TaskReminderChannelID   = "task_reminder_channel"
	TaskReminderMaxAttempts = 3
)

var namaBulanSingkat = [...]string{
	"Jan", "Feb", "Mar", "Apr", "Mei", "Jun",
	"Jul", "Agu", "Sep", "Okt", "Nov", "Des",
}

// CheckTaskReminders dijalankan oleh scheduler setiap menit.
func CheckTaskReminders() {
	CheckTaskRemindersAt(time.Now())
}

// CheckTaskRemindersAt memisahkan waktu sekarang agar logika bisa diuji.
func CheckTaskRemindersAt(now time.Time) {
	loc := utils.Jakarta
	nowWIB := now.In(loc)

	if nowWIB.Hour()*60+nowWIB.Minute() < taskReminderTimeMinutes() {
		return
	}

	today := time.Date(nowWIB.Year(), nowWIB.Month(), nowWIB.Day(), 0, 0, 0, 0, loc)
	windowEnd := today.AddDate(0, 0, 6) // due date hari ini sampai H+5 (inklusif)
	todayStr := today.Format("2006-01-02")

	var tasks []models.Task
	if err := database.DB.
		Where("is_completed = ? AND due_date IS NOT NULL AND due_date >= ? AND due_date < ?", false, today, windowEnd).
		Find(&tasks).Error; err != nil {
		log.Println("Task reminder: failed to get tasks:", err)
		return
	}
	if len(tasks) == 0 {
		return
	}

	taskIDs := make([]string, 0, len(tasks))
	for _, task := range tasks {
		taskIDs = append(taskIDs, task.ID)
	}

	var logs []models.TaskReminderLog
	if err := database.DB.
		Where("reminder_date = ? AND task_id IN ?", todayStr, taskIDs).
		Find(&logs).Error; err != nil {
		log.Println("Task reminder: failed to get reminder logs:", err)
		return
	}

	logByTask := make(map[string]models.TaskReminderLog, len(logs))
	for _, item := range logs {
		logByTask[item.TaskID] = item
	}

	deviceCache := make(map[string][]models.UserDevice)

	for _, task := range tasks {
		if task.DueDate == nil {
			continue
		}

		dueWIB := task.DueDate.In(loc)
		dueDate := time.Date(dueWIB.Year(), dueWIB.Month(), dueWIB.Day(), 0, 0, 0, 0, loc)
		daysLeft := daysBetween(today, dueDate)
		if daysLeft < 0 || daysLeft > 5 {
			continue
		}

		if existing, ok := logByTask[task.ID]; ok {
			if existing.Status == "sent" || existing.Attempts >= TaskReminderMaxAttempts {
				continue
			}
		}

		devices, ok := deviceCache[task.UserID]
		if !ok {
			if err := database.DB.Where("user_id = ?", task.UserID).Find(&devices).Error; err != nil {
				log.Println("Task reminder: failed to get devices:", err)
				continue
			}
			deviceCache[task.UserID] = devices
		}
		if len(devices) == 0 {
			continue
		}

		title, body := BuildTaskReminderMessage(task.Title, daysLeft, dueDate)
		dueDateStr := dueDate.Format("2006-01-02")
		data := map[string]string{
			"type":      "task_reminder",
			"task_id":   task.ID,
			"days_left": strconv.Itoa(daysLeft),
			"due_date":  dueDateStr,
			"route":     "tasks",
			"title":     title,
			"body":      body,
		}

		sentCount := 0
		var sendErrors []string
		for _, device := range devices {
			err := SendPushNotificationWithData(
				device.FMCToken,
				title,
				body,
				data,
				TaskReminderChannelID,
			)
			if err == nil {
				sentCount++
				continue
			}

			if messaging.IsUnregistered(err) {
				if delErr := database.DB.Delete(&models.UserDevice{}, "id = ?", device.ID).Error; delErr != nil {
					log.Println("Task reminder: failed to delete invalid device token:", delErr)
				}
				continue
			}

			sendErrors = append(sendErrors, err.Error())
		}

		errMessage := strings.Join(sendErrors, "; ")
		if len(errMessage) > 1000 {
			errMessage = errMessage[:1000]
		}

		status := "sent"
		if sentCount == 0 {
			status = "failed"
		}
		sentAt := nowWIB

		if existing, ok := logByTask[task.ID]; ok {
			existing.Attempts++
			existing.Status = status
			existing.DevicesSent = sentCount
			existing.ErrorMessage = errMessage
			existing.DueDate = dueDateStr
			existing.DaysLeft = daysLeft
			if status == "sent" {
				existing.SentAt = &sentAt
			}
			if err := database.DB.Save(&existing).Error; err != nil {
				log.Println("Task reminder: failed to update reminder log:", err)
			}
			continue
		}

		logEntry := models.TaskReminderLog{
			TaskID:       task.ID,
			UserID:       task.UserID,
			ReminderDate: todayStr,
			DueDate:      dueDateStr,
			DaysLeft:     daysLeft,
			Status:       status,
			Attempts:     1,
			DevicesSent:  sentCount,
			ErrorMessage: errMessage,
		}
		if status == "sent" {
			logEntry.SentAt = &sentAt
		}

		if err := database.DB.Create(&logEntry).Error; err != nil {
			// Unique key (task_id, reminder_date) mencegah pengiriman ganda
			// ketika cron berjalan ulang atau ada dua worker.
			log.Println("Task reminder: failed to create reminder log:", err)
			continue
		}

		if status == "sent" {
			log.Printf("Task reminder sent: task=%s user=%s days_left=%d devices=%d", task.ID, task.UserID, daysLeft, sentCount)
		} else {
			log.Printf("Task reminder failed: task=%s user=%s days_left=%d errors=%s", task.ID, task.UserID, daysLeft, errMessage)
		}
	}
}

func taskReminderTimeMinutes() int {
	value := "08:00"
	if config.AppConfig != nil && strings.TrimSpace(config.AppConfig.TaskReminderTime) != "" {
		value = strings.TrimSpace(config.AppConfig.TaskReminderTime)
	}

	parsed, err := time.Parse("15:04", value)
	if err != nil {
		log.Printf("Task reminder: invalid TASK_REMINDER_TIME %q, fallback to 08:00", value)
		return 8 * 60
	}
	return parsed.Hour()*60 + parsed.Minute()
}

func daysBetween(start, end time.Time) int {
	startDate := time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)
	endDate := time.Date(end.Year(), end.Month(), end.Day(), 0, 0, 0, 0, time.UTC)
	return int(endDate.Sub(startDate).Hours() / 24)
}

func BuildTaskReminderMessage(taskTitle string, daysLeft int, dueDate time.Time) (string, string) {
	title := strings.TrimSpace(taskTitle)
	if title == "" {
		title = "Tugas"
	}

	dueLabel := fmt.Sprintf("%d %s %d", dueDate.Day(), namaBulanSingkat[dueDate.Month()-1], dueDate.Year())

	switch daysLeft {
	case 0:
		return "Tugas Jatuh Tempo Hari Ini",
			fmt.Sprintf("\"%s\" harus selesai hari ini (%s).", title, dueLabel)
	case 1:
		return "Tugas Jatuh Tempo Besok",
			fmt.Sprintf("\"%s\" jatuh tempo besok (%s).", title, dueLabel)
	default:
		return fmt.Sprintf("Tugas Jatuh Tempo H-%d", daysLeft),
			fmt.Sprintf("\"%s\" jatuh tempo dalam %d hari (%s).", title, daysLeft, dueLabel)
	}
}

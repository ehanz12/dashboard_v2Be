package services

import (
	"be_dashboard/database"
	"be_dashboard/dto/responses"
	"be_dashboard/utils"
	"fmt"
	"time"
)

// computeSafeToSpend menghitung batas aman pengeluaran harian berdasarkan
// sisa saldo setelah diproyeksikan dengan rata-rata pengeluaran 30 hari terakhir.
func computeSafeToSpend(balance, last30DayExpense float64, daysRemaining int) (dailyAverage, safeToSpend float64) {
	if daysRemaining < 1 {
		daysRemaining = 1
	}
	dailyAverage = last30DayExpense / 30.0
	projected := dailyAverage * float64(daysRemaining)
	discretionary := balance - projected
	if discretionary < 0 {
		discretionary = 0
	}
	safeToSpend = discretionary / float64(daysRemaining)
	return dailyAverage, safeToSpend
}

func buildDispatchMessage(todayRemaining, todayExpense float64, pendingHabits, pendingTasks, overdueTasks, daysRemaining int) string {
	var msg string
	switch {
	case todayExpense == 0 && todayRemaining == 0:
		msg = "Belum ada transaksi hari ini. Catat pengeluaran agar batas aman harian makin akurat."
	case todayRemaining <= 0:
		msg = "Pengeluaran hari ini sudah mencapai batas aman. Tahan pengeluaran non-esensial sampai besok."
	default:
		msg = fmt.Sprintf("Masih aman dibelanjakan hari ini hingga Rp %s.", formatRupiah(todayRemaining))
	}

	if pendingHabits > 0 || pendingTasks > 0 || overdueTasks > 0 {
		msg += fmt.Sprintf(" %d habit", pendingHabits)
		if pendingTasks > 0 {
			msg += fmt.Sprintf(" & %d task", pendingTasks)
		}
		msg += " menunggu."
		if overdueTasks > 0 {
			msg += fmt.Sprintf(" %d task sudah lewat tenggat.", overdueTasks)
		}
	}
	return msg
}

func GetDashboardData(userID string) (responses.DashboardResponse, error) {
	var res responses.DashboardResponse

	now := utils.Now()
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, utils.Jakarta)
	dayEnd := dayStart.AddDate(0, 0, 1)
	daysInMonth := time.Date(now.Year(), now.Month()+1, 0, 0, 0, 0, 0, utils.Jakarta).Day()
	daysRemaining := daysInMonth - now.Day() + 1
	if daysRemaining < 1 {
		daysRemaining = 1
	}

	// ==========================================
	// 1. Finance Section (1 query agregat)
	// ==========================================
	type financeAgg struct {
		Income        float64 `gorm:"column:income"`
		Expense       float64 `gorm:"column:expense"`
		TodayExpense  float64 `gorm:"column:today_expense"`
		Last30Expense float64 `gorm:"column:last30_expense"`
	}
	var fin financeAgg
	if err := database.DB.Raw(`
		SELECT
			COALESCE(SUM(CASE WHEN type = 'income'  THEN amount ELSE 0 END), 0) AS income,
			COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0) AS expense,
			COALESCE(SUM(CASE WHEN type = 'expense' AND transaction_date >= ? AND transaction_date < ? THEN amount ELSE 0 END), 0) AS today_expense,
			COALESCE(SUM(CASE WHEN type = 'expense' AND transaction_date >= ? AND transaction_date < ? THEN amount ELSE 0 END), 0) AS last30_expense
		FROM transactions
		WHERE user_id = ?
	`, dayStart, dayEnd, dayStart.AddDate(0, 0, -29), dayEnd, userID).Scan(&fin).Error; err != nil {
		return responses.DashboardResponse{}, err
	}

	balance := fin.Income - fin.Expense
	dailyAverage, safeToSpend := computeSafeToSpend(balance, fin.Last30Expense, daysRemaining)
	todayRemaining := safeToSpend - fin.TodayExpense
	if todayRemaining < 0 {
		todayRemaining = 0
	}

	res.Finance = responses.FinanceDashboard{
		Income:         fin.Income,
		Expense:        fin.Expense,
		Balance:        balance,
		Saving:         balance,
		TodayExpense:   fin.TodayExpense,
		DailyAverage:   dailyAverage,
		SafeToSpend:    safeToSpend,
		TodayRemaining: todayRemaining,
		DaysRemaining:  daysRemaining,
	}

	// ==========================================
	// 2. Habits Section
	// ==========================================
	todayStr := now.Format("2006-01-02")
	yesterdayStr := dayStart.AddDate(0, 0, -1).Format("2006-01-02")
	weekday := now.Weekday().String()
	jsonVal := fmt.Sprintf("\"%s\"", weekday)

	type habitTodayResult struct {
		HabitID   string `gorm:"column:habit_id"`
		Name      string `gorm:"column:name"`
		Completed bool   `gorm:"column:completed"`
	}
	var habitsToday []habitTodayResult

	err := database.DB.
		Table("habits").
		Select(`
			habits.id as habit_id,
			habits.name,
			COALESCE(habit_logs.completed, false) as completed
		`).
		Joins(`
			LEFT JOIN habit_logs 
			ON habit_logs.habit_id = habits.id 
			AND habit_logs.log_date = ?
		`, todayStr).
		Where("habits.user_id = ? AND (habits.frequency = 'daily' OR JSON_CONTAINS(habits.days, ?))", userID, jsonVal).
		Scan(&habitsToday).Error
	if err != nil {
		return responses.DashboardResponse{}, err
	}

	completedToday := 0
	for _, h := range habitsToday {
		if h.Completed {
			completedToday++
		}
	}

	type habitAgg struct {
		CompletedDays int64 `gorm:"column:completed_days"`
		TotalLogs     int64 `gorm:"column:total_logs"`
	}
	var hAgg habitAgg
	if err := database.DB.Raw(`
		SELECT
			COALESCE(SUM(CASE WHEN habit_logs.completed = true THEN 1 ELSE 0 END), 0) AS completed_days,
			COUNT(habit_logs.id) AS total_logs
		FROM habit_logs
		JOIN habits ON habit_logs.habit_id = habits.id
		WHERE habits.user_id = ?
	`, userID).Scan(&hAgg).Error; err != nil {
		return responses.DashboardResponse{}, err
	}

	habitCompletionRate := 0
	if hAgg.TotalLogs > 0 {
		habitCompletionRate = int(float64(hAgg.CompletedDays) / float64(hAgg.TotalLogs) * 100)
	}

	// Fetch unique active dates to compute streak
	var activeDates []time.Time
	if err := database.DB.Raw(`
		SELECT DISTINCT habit_logs.log_date
		FROM habit_logs
		JOIN habits ON habit_logs.habit_id = habits.id
		WHERE habits.user_id = ? AND habit_logs.completed = true
		ORDER BY habit_logs.log_date DESC
	`, userID).Scan(&activeDates).Error; err != nil {
		return responses.DashboardResponse{}, err
	}

	currentStreak := 0
	longestStreak := 0

	dateStrings := make([]string, 0, len(activeDates))
	for _, d := range activeDates {
		dateStrings = append(dateStrings, d.Format("2006-01-02"))
	}

	dateMap := make(map[string]bool, len(dateStrings))
	for _, s := range dateStrings {
		dateMap[s] = true
	}

	if len(dateStrings) > 0 {
		if dateMap[todayStr] {
			currentStreak = 1
			checkDate := dayStart.AddDate(0, 0, -1)
			for dateMap[checkDate.Format("2006-01-02")] {
				currentStreak++
				checkDate = checkDate.AddDate(0, 0, -1)
			}
		} else if dateMap[yesterdayStr] {
			currentStreak = 1
			checkDate := dayStart.AddDate(0, 0, -2)
			for dateMap[checkDate.Format("2006-01-02")] {
				currentStreak++
				checkDate = checkDate.AddDate(0, 0, -1)
			}
		}

		longestStreak = 1
		tempStreak := 1
		for i := 0; i < len(dateStrings)-1; i++ {
			curr, _ := time.Parse("2006-01-02", dateStrings[i])
			next, _ := time.Parse("2006-01-02", dateStrings[i+1])

			if curr.AddDate(0, 0, -1).Equal(next) {
				tempStreak++
			} else {
				if tempStreak > longestStreak {
					longestStreak = tempStreak
				}
				tempStreak = 1
			}
		}
		if tempStreak > longestStreak {
			longestStreak = tempStreak
		}
	}

	res.Habits = responses.HabitsDashboard{
		CompletedToday: completedToday,
		TotalToday:     len(habitsToday),
		CurrentStreak:  currentStreak,
		LongestStreak:  longestStreak,
		CompletionRate: habitCompletionRate,
		CompletedDays:  int(hAgg.CompletedDays),
	}

	// ==========================================
	// 3. Tasks Section (1 query agregat)
	// ==========================================
	type taskAgg struct {
		CompletedToday int64 `gorm:"column:completed_today"`
		TotalToday     int64 `gorm:"column:total_today"`
		PendingToday   int64 `gorm:"column:pending_today"`
		TotalCount     int64 `gorm:"column:total_count"`
		CompletedCount int64 `gorm:"column:completed_count"`
		Overdue        int64 `gorm:"column:overdue"`
	}
	var tAgg taskAgg
	if err := database.DB.Raw(`
		SELECT
			COALESCE(SUM(CASE WHEN is_completed = true AND updated_at >= ? AND updated_at < ? THEN 1 ELSE 0 END), 0) AS completed_today,
			COALESCE(SUM(CASE WHEN due_date >= ? AND due_date < ? THEN 1 ELSE 0 END), 0) AS total_today,
			COALESCE(SUM(CASE WHEN is_completed = false AND due_date >= ? AND due_date < ? THEN 1 ELSE 0 END), 0) AS pending_today,
			COUNT(*) AS total_count,
			COALESCE(SUM(CASE WHEN is_completed = true THEN 1 ELSE 0 END), 0) AS completed_count,
			COALESCE(SUM(CASE WHEN is_completed = false AND due_date IS NOT NULL AND due_date < ? THEN 1 ELSE 0 END), 0) AS overdue
		FROM tasks
		WHERE user_id = ?
	`, dayStart, dayEnd, dayStart, dayEnd, dayStart, dayEnd, dayStart, userID).Scan(&tAgg).Error; err != nil {
		return responses.DashboardResponse{}, err
	}

	taskCompletionRate := 0
	if tAgg.TotalCount > 0 {
		taskCompletionRate = int(float64(tAgg.CompletedCount) / float64(tAgg.TotalCount) * 100)
	}

	res.Tasks = responses.TasksDashboard{
		CompletedToday: int(tAgg.CompletedToday),
		TotalToday:     int(tAgg.TotalToday),
		CompletionRate: taskCompletionRate,
		Overdue:        int(tAgg.Overdue),
	}

	// ==========================================
	// 4. Schedule Section
	// ==========================================
	dayOfWeek := int(now.Weekday())
	if dayOfWeek == 0 {
		dayOfWeek = 7
	}
	timeblocks, err := GetTimeblocksByUserID(userID, &dayOfWeek, &now)
	if err != nil {
		return responses.DashboardResponse{}, err
	}

	currentTimeStr := now.Format("15:04")
	nextEventName := "-"
	nextEventTime := "-"

	for _, tb := range timeblocks {
		if tb.StartTime > currentTimeStr {
			nextEventName = tb.ActivityName
			nextEventTime = tb.StartTime
			break
		}
	}

	res.Schedule = responses.ScheduleDashboard{
		TodayEvents: len(timeblocks),
		NextEvent:   nextEventName,
		NextTime:    nextEventTime,
	}

	// ==========================================
	// 5. Daily Dispatch Section
	// ==========================================
	pendingHabits := res.Habits.TotalToday - res.Habits.CompletedToday
	if pendingHabits < 0 {
		pendingHabits = 0
	}

	dispatchMessage := buildDispatchMessage(
		res.Finance.TodayRemaining,
		res.Finance.TodayExpense,
		pendingHabits,
		int(tAgg.PendingToday),
		res.Tasks.Overdue,
		daysRemaining,
	)

	res.Dispatch = responses.DispatchDashboard{
		Message:       dispatchMessage,
		PendingHabits: pendingHabits,
		PendingTasks:  int(tAgg.PendingToday),
		OverdueTasks:  res.Tasks.Overdue,
		NextEvent:     nextEventName,
		NextTime:      nextEventTime,
	}

	return res, nil
}

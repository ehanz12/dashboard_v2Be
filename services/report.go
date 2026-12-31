package services

import (
	"be_dashboard/database"
	"be_dashboard/dto/responses"
	"be_dashboard/utils"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

type reportRange struct {
	Period        string
	Start         time.Time
	End           time.Time
	PreviousStart time.Time
	PreviousEnd   time.Time
}

func resolveReportRange(period string) (reportRange, error) {
	now := utils.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, utils.Jakarta)

	switch strings.ToLower(strings.TrimSpace(period)) {
	case "", "weekly":
		end := today.AddDate(0, 0, 1)
		start := end.AddDate(0, 0, -7)
		return reportRange{
			Period:        "weekly",
			Start:         start,
			End:           end,
			PreviousStart: start.AddDate(0, 0, -7),
			PreviousEnd:   start,
		}, nil
	case "monthly":
		start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, utils.Jakarta)
		end := today.AddDate(0, 0, 1)
		previousStart := start.AddDate(0, -1, 0)
		previousEnd := previousStart.AddDate(0, 0, now.Day())
		return reportRange{
			Period:        "monthly",
			Start:         start,
			End:           end,
			PreviousStart: previousStart,
			PreviousEnd:   previousEnd,
		}, nil
	default:
		return reportRange{}, errors.New("period must be 'weekly' or 'monthly'")
	}
}

type reportFinanceSum struct {
	Income  float64
	Expense float64
}

func sumFinanceInRange(userID string, start, end time.Time) (reportFinanceSum, error) {
	var row reportFinanceSum
	err := database.DB.Raw(`
		SELECT
			COALESCE(SUM(CASE WHEN type = 'income'  THEN amount ELSE 0 END), 0) AS income,
			COALESCE(SUM(CASE WHEN type = 'expense' THEN amount ELSE 0 END), 0) AS expense
		FROM transactions
		WHERE user_id = ?
		  AND transaction_date >= ?
		  AND transaction_date < ?
	`, userID, start, end).Scan(&row).Error
	return row, err
}

// GetReportSummary mengembalikan laporan periodik (mingguan/bulanan) yang siap
// ditampilkan sebagai "Field Report" di aplikasi Android.
func GetReportSummary(userID, period string) (responses.ReportResponse, error) {
	rng, err := resolveReportRange(period)
	if err != nil {
		return responses.ReportResponse{}, err
	}

	currentFinance, err := sumFinanceInRange(userID, rng.Start, rng.End)
	if err != nil {
		return responses.ReportResponse{}, err
	}
	previousFinance, err := sumFinanceInRange(userID, rng.PreviousStart, rng.PreviousEnd)
	if err != nil {
		return responses.ReportResponse{}, err
	}

	net := currentFinance.Income - currentFinance.Expense
	savingsRate := 0
	if currentFinance.Income > 0 {
		savingsRate = int(math.Round(net / currentFinance.Income * 100))
	}
	expenseChange := 0.0
	if previousFinance.Expense > 0 {
		expenseChange = math.Round((currentFinance.Expense-previousFinance.Expense)/previousFinance.Expense*1000) / 10
	}

	// Habits
	type habitTotals struct {
		Completed int64 `gorm:"column:completed"`
		Total     int64 `gorm:"column:total"`
	}
	var habitSum habitTotals
	if err := database.DB.Raw(`
		SELECT
			COALESCE(SUM(CASE WHEN hl.completed = true THEN 1 ELSE 0 END), 0) AS completed,
			COUNT(hl.id) AS total
		FROM habit_logs hl
		JOIN habits h ON hl.habit_id = h.id
		WHERE h.user_id = ?
		  AND hl.log_date >= ?
		  AND hl.log_date < ?
	`, userID, rng.Start, rng.End).Scan(&habitSum).Error; err != nil {
		return responses.ReportResponse{}, err
	}
	habitRate := 0
	if habitSum.Total > 0 {
		habitRate = int(math.Round(float64(habitSum.Completed) / float64(habitSum.Total) * 100))
	}

	currentStreak, _, err := calcHabitStreak(userID)
	if err != nil {
		return responses.ReportResponse{}, err
	}

	// Tasks
	var tasksCompleted int64
	if err := database.DB.Table("tasks").
		Where("user_id = ? AND is_completed = ? AND updated_at >= ? AND updated_at < ?", userID, true, rng.Start, rng.End).
		Count(&tasksCompleted).Error; err != nil {
		return responses.ReportResponse{}, err
	}
	var tasksCreated int64
	if err := database.DB.Table("tasks").
		Where("user_id = ? AND created_at >= ? AND created_at < ?", userID, rng.Start, rng.End).
		Count(&tasksCreated).Error; err != nil {
		return responses.ReportResponse{}, err
	}
	taskRate := 0
	if tasksCreated > 0 {
		taskRate = int(math.Round(float64(tasksCompleted) / float64(tasksCreated) * 100))
		if taskRate > 100 {
			taskRate = 100
		}
	}

	// Top expense categories
	type categoryRow struct {
		Category string  `gorm:"column:category"`
		Amount   float64 `gorm:"column:amount"`
	}
	var catRows []categoryRow
	if err := database.DB.Raw(`
		SELECT
			COALESCE(c.name, 'Tanpa Kategori') AS category,
			COALESCE(SUM(t.amount), 0) AS amount
		FROM transactions t
		LEFT JOIN categories c ON t.category_id = c.id
		WHERE t.user_id = ?
		  AND t.type = 'expense'
		  AND t.transaction_date >= ?
		  AND t.transaction_date < ?
		GROUP BY t.category_id, c.name
		ORDER BY amount DESC
		LIMIT 3
	`, userID, rng.Start, rng.End).Scan(&catRows).Error; err != nil {
		return responses.ReportResponse{}, err
	}

	totalExpense := currentFinance.Expense
	topCategories := make([]responses.CategoryAnalyticsResponse, 0, len(catRows))
	for _, row := range catRows {
		pct := 0.0
		if totalExpense > 0 {
			pct = math.Round(row.Amount/totalExpense*10000) / 100
		}
		topCategories = append(topCategories, responses.CategoryAnalyticsResponse{
			Category:   row.Category,
			Amount:     row.Amount,
			Percentage: pct,
		})
	}

	// Insights
	insights := make([]string, 0, 5)
	hasData := currentFinance.Income > 0 || currentFinance.Expense > 0 ||
		habitSum.Total > 0 || tasksCreated > 0 || tasksCompleted > 0

	if !hasData {
		insights = append(insights, "Belum ada aktivitas pada periode ini. Mulai catat transaksi, habit, atau task agar laporan bisa dianalisis.")
	} else {
		if previousFinance.Expense > 0 {
			if expenseChange > 0 {
				insights = append(insights, fmt.Sprintf("Pengeluaran naik %.1f%% dibanding periode sebelumnya (Rp %s).", expenseChange, formatRupiah(currentFinance.Expense)))
			} else if expenseChange < 0 {
				insights = append(insights, fmt.Sprintf("Bagus! Pengeluaran turun %.1f%% dibanding periode sebelumnya (Rp %s).", math.Abs(expenseChange), formatRupiah(currentFinance.Expense)))
			} else {
				insights = append(insights, fmt.Sprintf("Pengeluaran stabil di Rp %s dibanding periode sebelumnya.", formatRupiah(currentFinance.Expense)))
			}
		} else if currentFinance.Expense > 0 {
			insights = append(insights, fmt.Sprintf("Total pengeluaran periode ini Rp %s.", formatRupiah(currentFinance.Expense)))
		}

		if currentFinance.Income > 0 {
			if savingsRate >= 20 {
				insights = append(insights, fmt.Sprintf("Rasio tabungan sehat: %d%% dari pemasukan periode ini.", savingsRate))
			} else if savingsRate >= 0 {
				insights = append(insights, fmt.Sprintf("Rasio tabungan %d%%. Targetkan minimal 20%% dengan menekan pengeluaran sekunder.", savingsRate))
			} else {
				insights = append(insights, "Pengeluaran melebihi pemasukan pada periode ini. Tinjau ulang kategori terbesar.")
			}
		} else if currentFinance.Expense > 0 {
			insights = append(insights, "Belum ada pemasukan tercatat pada periode ini.")
		}

		if len(topCategories) > 0 {
			top := topCategories[0]
			insights = append(insights, fmt.Sprintf("Kategori terbesar: %s (Rp %s, %.1f%% dari pengeluaran).", top.Category, formatRupiah(top.Amount), top.Percentage))
		}

		if habitSum.Total > 0 {
			insights = append(insights, fmt.Sprintf("%d dari %d habit selesai (%d%%) dengan streak aktif %d hari.", habitSum.Completed, habitSum.Total, habitRate, currentStreak))
		}
		if tasksCompleted > 0 || tasksCreated > 0 {
			insights = append(insights, fmt.Sprintf("%d task diselesaikan dari %d task baru pada periode ini.", tasksCompleted, tasksCreated))
		}
	}

	response := responses.ReportResponse{
		Period:    rng.Period,
		StartDate: rng.Start.Format("2006-01-02"),
		EndDate:   rng.End.AddDate(0, 0, -1).Format("2006-01-02"),
		Finance: responses.ReportFinance{
			Income:               currentFinance.Income,
			Expense:              currentFinance.Expense,
			Net:                  net,
			PreviousIncome:       previousFinance.Income,
			PreviousExpense:      previousFinance.Expense,
			ExpenseChangePercent: expenseChange,
			SavingsRate:          savingsRate,
		},
		Habits: responses.ReportHabits{
			Completed:      int(habitSum.Completed),
			Total:          int(habitSum.Total),
			CompletionRate: habitRate,
			CurrentStreak:  currentStreak,
		},
		Tasks: responses.ReportTasks{
			Completed:      int(tasksCompleted),
			Created:        int(tasksCreated),
			CompletionRate: taskRate,
		},
		TopCategories: topCategories,
		Insights:      insights,
		HasData:       hasData,
	}

	return response, nil
}

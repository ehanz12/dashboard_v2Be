package services

import (
	"be_dashboard/database"
	"be_dashboard/dto/requests"
	"be_dashboard/dto/responses"
	"be_dashboard/models"
	"be_dashboard/utils"
	"errors"
	"log"
	"math"
	"strings"
	"time"
)

func parseDateInJakarta(value string) (time.Time, error) {
	raw := strings.TrimSpace(value)
	if len(raw) > 10 {
		raw = raw[:10]
	}
	t, err := time.ParseInLocation("2006-01-02", raw, utils.Jakarta)
	if err != nil {
		return time.Time{}, errors.New("invalid date format, expected YYYY-MM-DD")
	}
	return t, nil
}

func isValidRecurringFrequency(frequency string) bool {
	switch frequency {
	case "daily", "weekly", "monthly", "yearly":
		return true
	default:
		return false
	}
}

func addMonthsWithAnchor(date time.Time, months, anchorDay int) time.Time {
	first := time.Date(date.Year(), date.Month()+time.Month(months), 1, 0, 0, 0, 0, date.Location())
	lastDay := time.Date(first.Year(), first.Month()+1, 0, 0, 0, 0, 0, date.Location()).Day()
	day := anchorDay
	if day < 1 {
		day = 1
	}
	if day > lastDay {
		day = lastDay
	}
	return time.Date(first.Year(), first.Month(), day, 0, 0, 0, 0, date.Location())
}

func advanceRecurringDate(date time.Time, frequency string, anchorDay int) time.Time {
	day := anchorDay
	if day <= 0 {
		day = date.Day()
	}
	switch frequency {
	case "daily":
		return date.AddDate(0, 0, 1)
	case "weekly":
		return date.AddDate(0, 0, 7)
	case "monthly":
		return addMonthsWithAnchor(date, 1, day)
	case "yearly":
		return addMonthsWithAnchor(date, 12, day)
	default:
		return date
	}
}

func toRecurringResponse(item models.RecurringTransaction) responses.RecurringTransactionResponse {
	var cat *responses.CategoryMiniResponse
	if item.CategoryID != nil && item.Category != nil && item.Category.ID != "" {
		cat = &responses.CategoryMiniResponse{ID: item.Category.ID, Name: item.Category.Name}
	}

	now := utils.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, utils.Jakarta)
	next := time.Date(item.NextDate.Year(), item.NextDate.Month(), item.NextDate.Day(), 0, 0, 0, 0, utils.Jakarta)
	daysUntil := int(next.Sub(today).Hours() / 24)

	var lastRun *string
	if item.LastRunDate != nil {
		s := item.LastRunDate.Format("2006-01-02")
		lastRun = &s
	}

	return responses.RecurringTransactionResponse{
		ID:          item.ID,
		Category:    cat,
		Amount:      item.Amount,
		Type:        item.Type,
		Description: item.Description,
		Frequency:   item.Frequency,
		NextDate:    item.NextDate.Format("2006-01-02"),
		LastRunDate: lastRun,
		IsActive:    item.IsActive,
		DaysUntil:   daysUntil,
		CreatedAt:   item.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   item.UpdatedAt.Format(time.RFC3339),
	}
}

func validateRecurringFields(amount float64, txType, frequency string) error {
	if amount <= 0 || math.IsNaN(amount) || math.IsInf(amount, 0) {
		return errors.New("amount must be greater than 0")
	}
	if txType != "income" && txType != "expense" {
		return errors.New("type must be 'income' or 'expense'")
	}
	if !isValidRecurringFrequency(frequency) {
		return errors.New("frequency must be daily, weekly, monthly, or yearly")
	}
	return nil
}

func resolveUserCategory(userID string, categoryID *string) (*string, error) {
	if categoryID == nil {
		return nil, nil
	}
	raw := strings.TrimSpace(*categoryID)
	if raw == "" {
		return nil, nil
	}
	var category models.Categories
	if err := database.DB.Where("id = ? AND user_id = ?", raw, userID).First(&category).Error; err != nil {
		return nil, errors.New("category not found")
	}
	id := category.ID
	return &id, nil
}

func GetRecurringByUserID(userID string) ([]responses.RecurringTransactionResponse, error) {
	var items []models.RecurringTransaction
	if err := database.DB.Preload("Category").
		Where("user_id = ?", userID).
		Order("is_active DESC, next_date ASC, created_at DESC").
		Find(&items).Error; err != nil {
		return nil, err
	}

	result := make([]responses.RecurringTransactionResponse, 0, len(items))
	for _, item := range items {
		result = append(result, toRecurringResponse(item))
	}
	return result, nil
}

func CreateRecurringService(userID string, req requests.CreateRecurringRequest) (responses.RecurringTransactionResponse, error) {
	txType := strings.ToLower(strings.TrimSpace(req.Type))
	frequency := strings.ToLower(strings.TrimSpace(req.Frequency))
	if err := validateRecurringFields(req.Amount, txType, frequency); err != nil {
		return responses.RecurringTransactionResponse{}, err
	}

	categoryID, err := resolveUserCategory(userID, req.CategoryID)
	if err != nil {
		return responses.RecurringTransactionResponse{}, err
	}

	now := utils.Now()
	startDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, utils.Jakarta)
	if strings.TrimSpace(req.StartDate) != "" {
		parsed, err := parseDateInJakarta(req.StartDate)
		if err != nil {
			return responses.RecurringTransactionResponse{}, err
		}
		startDate = parsed
	}

	item := models.RecurringTransaction{
		UserID:      userID,
		CategoryID:  categoryID,
		Amount:      req.Amount,
		Type:        txType,
		Description: strings.TrimSpace(req.Description),
		Frequency:   frequency,
		NextDate:    startDate,
		AnchorDay:   startDate.Day(),
		IsActive:    true,
	}

	if err := database.DB.Create(&item).Error; err != nil {
		return responses.RecurringTransactionResponse{}, errors.New("failed to create recurring transaction")
	}
	if err := database.DB.Preload("Category").First(&item, "id = ?", item.ID).Error; err != nil {
		return toRecurringResponse(item), nil
	}
	return toRecurringResponse(item), nil
}

func UpdateRecurringService(userID, id string, req requests.UpdateRecurringRequest) (responses.RecurringTransactionResponse, error) {
	var item models.RecurringTransaction
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&item).Error; err != nil {
		return responses.RecurringTransactionResponse{}, errors.New("recurring transaction not found")
	}

	if req.CategoryID != nil {
		categoryID, err := resolveUserCategory(userID, req.CategoryID)
		if err != nil {
			return responses.RecurringTransactionResponse{}, err
		}
		item.CategoryID = categoryID
	}
	if req.Amount != nil {
		if *req.Amount <= 0 || math.IsNaN(*req.Amount) || math.IsInf(*req.Amount, 0) {
			return responses.RecurringTransactionResponse{}, errors.New("amount must be greater than 0")
		}
		item.Amount = *req.Amount
	}
	if req.Type != nil {
		txType := strings.ToLower(strings.TrimSpace(*req.Type))
		if txType != "income" && txType != "expense" {
			return responses.RecurringTransactionResponse{}, errors.New("type must be 'income' or 'expense'")
		}
		item.Type = txType
	}
	if req.Description != nil {
		item.Description = strings.TrimSpace(*req.Description)
	}
	if req.Frequency != nil {
		frequency := strings.ToLower(strings.TrimSpace(*req.Frequency))
		if !isValidRecurringFrequency(frequency) {
			return responses.RecurringTransactionResponse{}, errors.New("frequency must be daily, weekly, monthly, or yearly")
		}
		item.Frequency = frequency
	}
	if req.NextDate != nil {
		parsed, err := parseDateInJakarta(*req.NextDate)
		if err != nil {
			return responses.RecurringTransactionResponse{}, err
		}
		item.NextDate = parsed
		item.AnchorDay = parsed.Day()
	}
	if req.IsActive != nil {
		item.IsActive = *req.IsActive
	}

	if err := database.DB.Omit("Category").Save(&item).Error; err != nil {
		return responses.RecurringTransactionResponse{}, errors.New("failed to update recurring transaction")
	}
	if err := database.DB.Preload("Category").First(&item, "id = ?", item.ID).Error; err != nil {
		return toRecurringResponse(item), nil
	}
	return toRecurringResponse(item), nil
}

func DeleteRecurringService(userID, id string) error {
	var item models.RecurringTransaction
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&item).Error; err != nil {
		return errors.New("recurring transaction not found")
	}
	if err := database.DB.Delete(&item).Error; err != nil {
		return errors.New("failed to delete recurring transaction")
	}
	return nil
}

// RunRecurringTransactions dijalankan oleh cron untuk membuat transaksi otomatis
// dari template berulang yang sudah jatuh tempo, lalu memajukan next_date.
func RunRecurringTransactions() error {
	now := utils.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, utils.Jakarta)

	var items []models.RecurringTransaction
	if err := database.DB.
		Where("is_active = ? AND next_date <= ?", true, today).
		Find(&items).Error; err != nil {
		return err
	}

	for _, item := range items {
		if err := processRecurringItem(item, today); err != nil {
			log.Printf("recurring %s failed: %v", item.ID, err)
		}
	}
	return nil
}

func processRecurringItem(item models.RecurringTransaction, today time.Time) error {
	tx := database.DB.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	nextDate := item.NextDate
	lastProcessed := item.NextDate
	guard := 0

	for !nextDate.After(today) {
		guard++
		if guard > 370 {
			break
		}

		transaction := models.Transactions{
			UserID:          item.UserID,
			CategoryID:      item.CategoryID,
			Amount:          item.Amount,
			Type:            item.Type,
			Description:     item.Description,
			TransactionDate: nextDate,
		}
		if err := tx.Create(&transaction).Error; err != nil {
			tx.Rollback()
			return err
		}

		lastProcessed = nextDate
		nextDate = advanceRecurringDate(nextDate, item.Frequency, item.AnchorDay)
	}

	item.NextDate = nextDate
	item.LastRunDate = &lastProcessed
	if err := tx.Omit("Category").Save(&item).Error; err != nil {
		tx.Rollback()
		return err
	}
	if err := tx.Commit().Error; err != nil {
		return err
	}
	return nil
}

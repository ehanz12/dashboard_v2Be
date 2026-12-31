package services

import (
	"be_dashboard/database"
	"be_dashboard/dto/requests"
	"be_dashboard/dto/responses"
	"be_dashboard/models"
	"be_dashboard/utils"
	"errors"
	"math"
	"time"
)

func budgetExists(userID string, categoryID *string, excludeID string) (bool, error) {
	q := database.DB.Model(&models.Budget{}).Where("user_id = ?", userID)
	if categoryID == nil {
		q = q.Where("category_id IS NULL")
	} else {
		q = q.Where("category_id = ?", *categoryID)
	}
	if excludeID != "" {
		q = q.Where("id <> ?", excludeID)
	}
	var count int64
	if err := q.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func toBudgetResponse(budget models.Budget, spent float64) responses.BudgetResponse {
	var cat *responses.CategoryMiniResponse
	if budget.CategoryID != nil && budget.Category != nil && budget.Category.ID != "" {
		cat = &responses.CategoryMiniResponse{ID: budget.Category.ID, Name: budget.Category.Name}
	}

	remaining := budget.Amount - spent
	percentage := 0
	if budget.Amount > 0 {
		percentage = int(math.Round(spent / budget.Amount * 100))
	}

	return responses.BudgetResponse{
		ID:         budget.ID,
		Category:   cat,
		Amount:     budget.Amount,
		Spent:      spent,
		Remaining:  remaining,
		Percentage: percentage,
		IsOver:     spent > budget.Amount,
		CreatedAt:  budget.CreatedAt.Format(time.RFC3339),
		UpdatedAt:  budget.UpdatedAt.Format(time.RFC3339),
	}
}

func GetBudgetsByUserID(userID string) ([]responses.BudgetResponse, error) {
	var budgets []models.Budget
	if err := database.DB.Preload("Category").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&budgets).Error; err != nil {
		return nil, err
	}

	now := utils.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, utils.Jakarta)
	monthEnd := monthStart.AddDate(0, 1, 0)

	type categorySum struct {
		CategoryID *string `gorm:"column:category_id"`
		Total      float64 `gorm:"column:total"`
	}
	var rows []categorySum
	if err := database.DB.Raw(`
		SELECT category_id, COALESCE(SUM(amount), 0) AS total
		FROM transactions
		WHERE user_id = ?
		  AND type = 'expense'
		  AND transaction_date >= ?
		  AND transaction_date < ?
		GROUP BY category_id
	`, userID, monthStart, monthEnd).Scan(&rows).Error; err != nil {
		return nil, err
	}

	byCategory := make(map[string]float64, len(rows))
	totalSpent := 0.0
	for _, row := range rows {
		totalSpent += row.Total
		if row.CategoryID != nil && *row.CategoryID != "" {
			byCategory[*row.CategoryID] += row.Total
		}
	}

	result := make([]responses.BudgetResponse, 0, len(budgets))
	for _, budget := range budgets {
		spent := totalSpent
		if budget.CategoryID != nil && *budget.CategoryID != "" {
			spent = byCategory[*budget.CategoryID]
		}
		result = append(result, toBudgetResponse(budget, spent))
	}
	return result, nil
}

func CreateBudgetService(userID string, req requests.CreateBudgetRequest) (responses.BudgetResponse, error) {
	if req.Amount <= 0 || math.IsNaN(req.Amount) || math.IsInf(req.Amount, 0) {
		return responses.BudgetResponse{}, errors.New("amount must be greater than 0")
	}

	categoryID, err := resolveUserCategory(userID, req.CategoryID)
	if err != nil {
		return responses.BudgetResponse{}, err
	}

	exists, err := budgetExists(userID, categoryID, "")
	if err != nil {
		return responses.BudgetResponse{}, err
	}
	if exists {
		return responses.BudgetResponse{}, errors.New("budget for this category already exists")
	}

	budget := models.Budget{
		UserID:     userID,
		CategoryID: categoryID,
		Amount:     req.Amount,
	}
	if err := database.DB.Create(&budget).Error; err != nil {
		return responses.BudgetResponse{}, errors.New("failed to create budget")
	}
	if err := database.DB.Preload("Category").First(&budget, "id = ?", budget.ID).Error; err != nil {
		return toBudgetResponse(budget, 0), nil
	}

	// Hitung spent berjalan untuk response awal.
	now := utils.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, utils.Jakarta)
	monthEnd := monthStart.AddDate(0, 1, 0)
	var spent float64
	q := database.DB.Model(&models.Transactions{}).
		Where("user_id = ? AND type = ? AND transaction_date >= ? AND transaction_date < ?", userID, "expense", monthStart, monthEnd)
	if budget.CategoryID != nil {
		q = q.Where("category_id = ?", *budget.CategoryID)
	}
	if err := q.Select("COALESCE(SUM(amount), 0)").Scan(&spent).Error; err != nil {
		return toBudgetResponse(budget, 0), nil
	}
	return toBudgetResponse(budget, spent), nil
}

func UpdateBudgetService(userID, id string, req requests.UpdateBudgetRequest) (responses.BudgetResponse, error) {
	var budget models.Budget
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&budget).Error; err != nil {
		return responses.BudgetResponse{}, errors.New("budget not found")
	}

	if req.CategoryID != nil {
		categoryID, err := resolveUserCategory(userID, req.CategoryID)
		if err != nil {
			return responses.BudgetResponse{}, err
		}
		exists, err := budgetExists(userID, categoryID, budget.ID)
		if err != nil {
			return responses.BudgetResponse{}, err
		}
		if exists {
			return responses.BudgetResponse{}, errors.New("budget for this category already exists")
		}
		budget.CategoryID = categoryID
	}
	if req.Amount != nil {
		if *req.Amount <= 0 || math.IsNaN(*req.Amount) || math.IsInf(*req.Amount, 0) {
			return responses.BudgetResponse{}, errors.New("amount must be greater than 0")
		}
		budget.Amount = *req.Amount
	}

	if err := database.DB.Omit("Category").Save(&budget).Error; err != nil {
		return responses.BudgetResponse{}, errors.New("failed to update budget")
	}

	budgets, err := GetBudgetsByUserID(userID)
	if err != nil {
		return toBudgetResponse(budget, 0), nil
	}
	for _, b := range budgets {
		if b.ID == budget.ID {
			return b, nil
		}
	}
	return toBudgetResponse(budget, 0), nil
}

func DeleteBudgetService(userID, id string) error {
	var budget models.Budget
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&budget).Error; err != nil {
		return errors.New("budget not found")
	}
	if err := database.DB.Delete(&budget).Error; err != nil {
		return errors.New("failed to delete budget")
	}
	return nil
}

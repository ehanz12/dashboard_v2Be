package services

import (
	"be_dashboard/database"
	"be_dashboard/dto/requests"
	"be_dashboard/dto/responses"
	"be_dashboard/models"
	"be_dashboard/utils"
	"errors"
	"math"
	"sort"
	"strings"
	"time"
)

func parseGoalDeadline(value *string) (*time.Time, error) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil, nil
	}
	raw := strings.TrimSpace(*value)
	if len(raw) > 10 {
		raw = raw[:10]
	}
	t, err := time.ParseInLocation("2006-01-02", raw, utils.Jakarta)
	if err != nil {
		return nil, errors.New("invalid deadline format, expected YYYY-MM-DD")
	}
	return &t, nil
}

func computeGoalProgress(current, target float64) int {
	if target <= 0 {
		return 0
	}
	progress := int(math.Round(current / target * 100))
	if progress < 0 {
		return 0
	}
	if progress > 100 {
		return 100
	}
	return progress
}

func toGoalResponse(goal models.Goal) responses.GoalResponse {
	remaining := goal.TargetAmount - goal.CurrentAmount
	if remaining < 0 {
		remaining = 0
	}
	completed := goal.TargetAmount > 0 && goal.CurrentAmount >= goal.TargetAmount

	var deadlineStr *string
	var daysLeft *int
	isOverdue := false
	if goal.Deadline != nil {
		formatted := goal.Deadline.Format("2006-01-02")
		deadlineStr = &formatted
		if !completed {
			now := utils.Now()
			today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, utils.Jakarta)
			deadlineDate := time.Date(goal.Deadline.Year(), goal.Deadline.Month(), goal.Deadline.Day(), 0, 0, 0, 0, utils.Jakarta)
			days := int(deadlineDate.Sub(today).Hours() / 24)
			daysLeft = &days
			isOverdue = days < 0
		}
	}

	return responses.GoalResponse{
		ID:              goal.ID,
		Title:           goal.Title,
		Description:     goal.Description,
		TargetAmount:    goal.TargetAmount,
		CurrentAmount:   goal.CurrentAmount,
		RemainingAmount: remaining,
		Progress:        computeGoalProgress(goal.CurrentAmount, goal.TargetAmount),
		Deadline:        deadlineStr,
		DaysLeft:        daysLeft,
		IsCompleted:     completed,
		IsOverdue:       isOverdue,
		CreatedAt:       goal.CreatedAt.Format(time.RFC3339),
		UpdatedAt:       goal.UpdatedAt.Format(time.RFC3339),
	}
}

func validateGoal(title string, target, current float64) error {
	if strings.TrimSpace(title) == "" {
		return errors.New("title is required")
	}
	if target <= 0 || math.IsNaN(target) || math.IsInf(target, 0) {
		return errors.New("target_amount must be greater than 0")
	}
	if current < 0 || math.IsNaN(current) || math.IsInf(current, 0) {
		return errors.New("current_amount cannot be negative")
	}
	return nil
}

func GetGoalsByUserID(userID string) ([]responses.GoalResponse, error) {
	var goals []models.Goal
	if err := database.DB.Where("user_id = ?", userID).Order("created_at DESC").Find(&goals).Error; err != nil {
		return nil, err
	}

	result := make([]responses.GoalResponse, 0, len(goals))
	for _, goal := range goals {
		result = append(result, toGoalResponse(goal))
	}

	// Misi yang belum selesai tampil lebih dulu, yang selesai di bagian bawah.
	sort.SliceStable(result, func(i, j int) bool {
		return !result[i].IsCompleted && result[j].IsCompleted
	})
	return result, nil
}

func CreateGoalService(userID string, req requests.CreateGoalRequest) (responses.GoalResponse, error) {
	if err := validateGoal(req.Title, req.TargetAmount, req.CurrentAmount); err != nil {
		return responses.GoalResponse{}, err
	}

	deadline, err := parseGoalDeadline(req.Deadline)
	if err != nil {
		return responses.GoalResponse{}, err
	}

	goal := models.Goal{
		UserID:        userID,
		Title:         strings.TrimSpace(req.Title),
		Description:   req.Description,
		TargetAmount:  req.TargetAmount,
		CurrentAmount: req.CurrentAmount,
		Deadline:      deadline,
	}

	if err := database.DB.Create(&goal).Error; err != nil {
		return responses.GoalResponse{}, errors.New("failed to create goal")
	}
	return toGoalResponse(goal), nil
}

func UpdateGoalService(userID, id string, req requests.UpdateGoalRequest) (responses.GoalResponse, error) {
	var goal models.Goal
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&goal).Error; err != nil {
		return responses.GoalResponse{}, errors.New("goal not found")
	}

	if req.Title != nil {
		trimmed := strings.TrimSpace(*req.Title)
		if trimmed == "" {
			return responses.GoalResponse{}, errors.New("title is required")
		}
		goal.Title = trimmed
	}
	if req.Description != nil {
		goal.Description = *req.Description
	}
	if req.TargetAmount != nil {
		if *req.TargetAmount <= 0 || math.IsNaN(*req.TargetAmount) || math.IsInf(*req.TargetAmount, 0) {
			return responses.GoalResponse{}, errors.New("target_amount must be greater than 0")
		}
		goal.TargetAmount = *req.TargetAmount
	}
	if req.CurrentAmount != nil {
		if *req.CurrentAmount < 0 || math.IsNaN(*req.CurrentAmount) || math.IsInf(*req.CurrentAmount, 0) {
			return responses.GoalResponse{}, errors.New("current_amount cannot be negative")
		}
		goal.CurrentAmount = *req.CurrentAmount
	}
	if req.Deadline != nil {
		deadline, err := parseGoalDeadline(req.Deadline)
		if err != nil {
			return responses.GoalResponse{}, err
		}
		goal.Deadline = deadline
	}

	if err := database.DB.Save(&goal).Error; err != nil {
		return responses.GoalResponse{}, errors.New("failed to update goal")
	}
	return toGoalResponse(goal), nil
}

func ContributeGoalService(userID, id string, req requests.ContributeGoalRequest) (responses.GoalResponse, error) {
	if req.Amount == 0 || math.IsNaN(req.Amount) || math.IsInf(req.Amount, 0) {
		return responses.GoalResponse{}, errors.New("amount cannot be zero")
	}

	var goal models.Goal
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&goal).Error; err != nil {
		return responses.GoalResponse{}, errors.New("goal not found")
	}

	nextAmount := goal.CurrentAmount + req.Amount
	if nextAmount < 0 {
		return responses.GoalResponse{}, errors.New("insufficient goal balance")
	}
	goal.CurrentAmount = nextAmount

	if err := database.DB.Save(&goal).Error; err != nil {
		return responses.GoalResponse{}, errors.New("failed to update goal")
	}
	return toGoalResponse(goal), nil
}

func DeleteGoalService(userID, id string) error {
	var goal models.Goal
	if err := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&goal).Error; err != nil {
		return errors.New("goal not found")
	}
	if err := database.DB.Delete(&goal).Error; err != nil {
		return errors.New("failed to delete goal")
	}
	return nil
}

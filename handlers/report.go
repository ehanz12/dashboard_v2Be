package handlers

import (
	"be_dashboard/services"

	"github.com/gofiber/fiber/v2"
)

func GetReportSummaryHandler(c *fiber.Ctx) error {
	userID := c.Locals("user_id").(string)
	period := c.Query("period", "weekly")

	data, err := services.GetReportSummary(userID, period)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"message": "Success",
		"data":    data,
	})
}

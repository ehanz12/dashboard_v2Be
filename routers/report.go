package routers

import (
	"be_dashboard/handlers"
	"be_dashboard/middleware"

	"github.com/gofiber/fiber/v2"
)

func SetupReportRoutes(api fiber.Router) {
	reports := api.Group("/reports")
	reports.Get("/summary", middleware.ProtectedRoute, handlers.GetReportSummaryHandler)
}

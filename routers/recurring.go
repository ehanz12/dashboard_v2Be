package routers

import (
	"be_dashboard/handlers"
	"be_dashboard/middleware"

	"github.com/gofiber/fiber/v2"
)

func SetupRecurringRoutes(api fiber.Router) {
	recurring := api.Group("/recurring")

	recurring.Get("/", middleware.ProtectedRoute, handlers.GetRecurringHandler)
	recurring.Post("/", middleware.ProtectedRoute, handlers.CreateRecurringHandler)
	recurring.Patch("/:id", middleware.ProtectedRoute, handlers.UpdateRecurringHandler)
	recurring.Delete("/:id", middleware.ProtectedRoute, handlers.DeleteRecurringHandler)
}

func SetupBudgetRoutes(api fiber.Router) {
	budgets := api.Group("/budgets")

	budgets.Get("/", middleware.ProtectedRoute, handlers.GetBudgetsHandler)
	budgets.Post("/", middleware.ProtectedRoute, handlers.CreateBudgetHandler)
	budgets.Patch("/:id", middleware.ProtectedRoute, handlers.UpdateBudgetHandler)
	budgets.Delete("/:id", middleware.ProtectedRoute, handlers.DeleteBudgetHandler)
}

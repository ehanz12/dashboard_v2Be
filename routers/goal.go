package routers

import (
	"be_dashboard/handlers"
	"be_dashboard/middleware"

	"github.com/gofiber/fiber/v2"
)

func SetupGoalRoutes(api fiber.Router) {
	goal := api.Group("/goals")

	goal.Get("/", middleware.ProtectedRoute, handlers.GetGoalsHandler)
	goal.Post("/", middleware.ProtectedRoute, handlers.CreateGoalHandler)
	goal.Patch("/:id", middleware.ProtectedRoute, handlers.UpdateGoalHandler)
	goal.Post("/:id/contribute", middleware.ProtectedRoute, handlers.ContributeGoalHandler)
	goal.Delete("/:id", middleware.ProtectedRoute, handlers.DeleteGoalHandler)
}

package routers

import (
	"be_dashboard/handlers"
	"be_dashboard/middleware"

	"github.com/gofiber/fiber/v2"
)

func SetupRouteAuth(api fiber.Router) {
	auth := api.Group("/auth")

	//register
	auth.Post("/register", handlers.CreateAuthHandler)

	//login
	auth.Post("/login", handlers.LoginAuthHandler)

	// verify email
	auth.Post("/verify-email", handlers.VerifyEmailHandler)

	// forgot password & reset password
	auth.Post("/forgot-password", handlers.ForgotPasswordHandler)
	auth.Post("/reset-password", handlers.ResetPasswordHandler)

	// google oauth (id token)
	auth.Post("/google", handlers.GoogleAuthHandler)

	//me
	auth.Get("/me", middleware.ProtectedRoute, handlers.MeAuthHandler)

	//edit
	auth.Put("/edit", middleware.ProtectedRoute, handlers.EditMeAuthHandler)

	//change password
	auth.Patch("/change-password", middleware.ProtectedRoute, handlers.ChangePasswordAuthHandler)
}

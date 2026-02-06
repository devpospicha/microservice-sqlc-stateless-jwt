package routes

import (
	http "auth-service/internal/delivery/http"

	"github.com/gofiber/fiber/v2"
)

// RegisterRoutes sets up all the endpoints for the Auth Service
func RegisterRoutes(app fiber.Router, handler *http.AuthHandler) {
	// Create a versioned group
	v1 := app.Group("/api/v1")

	// Auth routes
	v1.Post("/signup", handler.Signup)
	v1.Post("/login", handler.Login)
	v1.Post("/logout", handler.Logout)
	v1.Get("/validate", handler.Validate)
}

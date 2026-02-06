package router

import (
	"room-service/config"
	"room-service/internal/delivery/http"
	"room-service/pkg/middleware"

	"github.com/gofiber/fiber/v2"
)

func RegisterRoomRoutes(router fiber.Router, handler *http.RoomHandler, cfg *config.Config) {
	rooms := router.Group("/rooms", middleware.AuthMiddleware(cfg.JWTSecret))
	// Public
	rooms.Get("/", handler.ListRooms)
	// Restrited
	rooms.Post("/", middleware.RequireRole(1), handler.CreateRoom)
	rooms.Put("/:id", middleware.RequireRole(1), handler.UpdateRoom)
	rooms.Patch("/:id/status", middleware.RequireRole(1), handler.UpdateStatus)
}

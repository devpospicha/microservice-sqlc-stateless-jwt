package http

import (
	"room-service/internal/domain"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type RoomHandler struct {
	service domain.RoomService
}

func NewRoomHandler(service domain.RoomService) *RoomHandler {
	return &RoomHandler{service: service}
}

// ListRooms handles GET /rooms?page=1&size=10&search=deluxe
func (h *RoomHandler) ListRooms(c *fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	size, _ := strconv.Atoi(c.Query("size", "10"))
	search := c.Query("search", "")

	result, err := h.service.List(c.Context(), int32(page), int32(size), search)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(result)
}

// CreateRoom handles POST /rooms
func (h *RoomHandler) CreateRoom(c *fiber.Ctx) error {
	var req domain.Room
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Cannot parse JSON",
		})
	}
	room, err := h.service.CreateRoom(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(room)
}

// UpdateStatus handles PATCH /rooms/:id/status
func (h *RoomHandler) UpdateStatus(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid ID format",
		})
	}
	var req struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}
	// FIX: Changed UpdateStatus to UpdateRoomStatus to match your domain interface
	err = h.service.UpdateRoomStatus(c.Context(), int32(id), req.Status)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.SendStatus(fiber.StatusNoContent)
}
func (h *RoomHandler) UpdateRoom(c *fiber.Ctx) error {
	id, _ := c.ParamsInt("id")
	var req domain.Room
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}

	room, err := h.service.UpdateRoom(c.Context(), int32(id), req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(room)
}

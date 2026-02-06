package middleware

import (
	"fmt"
	"room-service/pkg/utils"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// AuthMiddleware validates the JWT and stores claims in Locals
func AuthMiddleware(secret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		//fmt.Println("Header Received:", authHeader)
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Missing token"})
		}

		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid token format"})
		}
		//fmt.Printf(secret)
		claims, err := utils.ValidateToken(tokenParts[1], secret)
		if err != nil {
			fmt.Println("JWT Validation Error:", err)
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
		}

		// Store claims in Fiber's context locals
		c.Locals("user", claims)
		return c.Next()
	}
}

// RequireRole checks if the user in Locals has the required role
func RequireRole(role int) fiber.Handler {
	return func(c *fiber.Ctx) error {
		user := c.Locals("user")
		if user == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "User not authenticated"})
		}

		claims := user.(*utils.Claims)
		if claims.RoleID != role {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Forbidden: insufficient permissions"})
		}

		return c.Next()
	}
}

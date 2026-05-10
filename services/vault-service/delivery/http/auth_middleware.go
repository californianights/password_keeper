package http

import (
	"github.com/gofiber/fiber/v2"
)

func AuthMiddleware(svc Service) fiber.Handler {
    return func(c *fiber.Ctx) error {
        tokenStr := c.Get("Authorization")
        if tokenStr == "" {
            return c.Status(401).JSON(fiber.Map{"error": "missing token"})
        }
        if len(tokenStr) > 7 && tokenStr[:7] == "Bearer " {
            tokenStr = tokenStr[7:]
        }
        ownerID, err := svc.ValidateToken(tokenStr)
        if err != nil {
            return c.Status(401).JSON(fiber.Map{"error": "invalid token"})
        }
        c.Locals("owner_id", ownerID)
        return c.Next()
    }
}

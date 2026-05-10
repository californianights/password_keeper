package http

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
)

// SetupRoutes register all routes
// @title User Service API
// @version 1.0
// @description API for authentification
// @host localhost:8080
// @BasePath /api/v1
// @schemes http
func SetupRoutes(app *fiber.App, h *AuthHandler) {
	api := app.Group("/api/v1")

	docs := app.Group("/docs")
	docs.Get("/swagger/*", swagger.HandlerDefault)

	RegisterAuthRoutes(api.Group("/auth"), h)
}

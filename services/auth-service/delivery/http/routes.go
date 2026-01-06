package http

import "github.com/gofiber/fiber/v2"

func SetupRoutes(app *fiber.App, handler *AuthHandler) {
	api := app.Group("/api/v1/auth")

	api.Post("/register", handler.Register)
	api.Post("/login", handler.Login)
}

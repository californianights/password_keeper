package http

import "github.com/gofiber/fiber/v2"

func SetupRoutes(app *fiber.App, handler *VaultHandler) {
	api := app.Group("/api/v1/vault")

	api.Use(AuthMiddleware(handler.svc))

	api.Post("/items", handler.CreateItem)
	api.Get("/items", handler.GetItems)
	api.Put("/items/:id", handler.UpdateItem)
	api.Get("/items/:id", handler.GetItem)
	api.Get("/items/:id/versions", handler.GetItemsVersions)
	api.Get("/items/search", handler.Search)
	api.Delete("/items/:id", handler.DeleteItem)
}

package http

import (
	dto "auth-service/delivery/profile/http/dto"
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type Service interface {
	Register(ctx context.Context, email, password string) error
	UpdateUser(ctx context.Context, id uuid.UUID, password, email string) error
	DeleteUser(ctx context.Context, id uuid.UUID) error
}

type ProfileHandler struct {
	s Service
}

func NewProfileHandler(s Service) *ProfileHandler {
	return &ProfileHandler{s: s}
}

func RegisterProfileRoutes(router fiber.Router, h *ProfileHandler) {
	router.Post("/register", h.Register)
	router.Post("secret/update/:id", h.Update)
	router.Post("secret/delete/:id", h.Delete)
}

func (h *ProfileHandler) Register(c *fiber.Ctx) error {
	var req dto.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	if err := h.s.Register(c.UserContext(), req.Email, req.Password); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(fiber.Map{"status": "created"})
}

func (h *ProfileHandler) Update(c *fiber.Ctx) error {
	var req dto.UpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid user id"})
	}
	if err := h.s.UpdateUser(c.UserContext(), userID, req.Password, req.Email); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(200).JSON(fiber.Map{"status": "updated"})
}

func (h *ProfileHandler) Delete(c *fiber.Ctx) error {
	userID, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid user id"})
	}
	if err := h.s.DeleteUser(c.UserContext(), userID); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(200).JSON(fiber.Map{"status": "deleted"})
}

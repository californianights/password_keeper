package http

import (
	"github.com/gofiber/fiber/v2"
)

type Service interface {
	Register(email, password string) error
	Login(email, password string) (string, error)
}

type AuthHandler struct {
	svc Service
}

func NewAuthHandler(svc Service) *AuthHandler {
	return &AuthHandler{svc: svc}
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var r registerRequest
	if err := c.BodyParser(&r); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	if err := h.svc.Register(r.Email, r.Password); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(fiber.Map{"status": "created"})
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var r loginRequest
	if err := c.BodyParser(&r); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	token, err := h.svc.Login(r.Email, r.Password)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "unauthorized"})
	}
	return c.JSON(fiber.Map{"token": token})
}

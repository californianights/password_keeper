package http

import (
	"auth-service/delivery/auth/http/dto"
	"auth-service/internal/domain/models"
	"context"

	"github.com/gofiber/fiber/v2"
)

type Service interface {
	Login(ctx context.Context, creds models.Credentials) (*models.AccessToken, *models.RefreshToken, error)
	Logout(ctx context.Context, refreshToken string) error
	Refresh(ctx context.Context, refreshToken string) (*models.AccessToken, *models.RefreshToken, error)
	Validate(ctx context.Context, accessToken string) (*models.Claims, error)
}

type AuthHandler struct {
	service Service
}

func NewAuthHandler(s Service) *AuthHandler {
	return &AuthHandler{service: s}
}

func RegisterAuthRoutes(router fiber.Router, h *AuthHandler) {
	router.Post("/login", h.Login)
	router.Post("/logout", h.Logout)
	router.Post("/refresh", h.Refresh)
	router.Post("/validate", h.Validate)
}

// Login godoc
// @Summary User login
// @Description Authenticates a user using email and password and returns access and refresh tokens.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Login credentials"
// @Success 200 {object} dto.LoginResponse "Successfully authenticated"
// @Failure 400 {object} map[string]interface{} "Invalid request body"
// @Failure 401 {object} map[string]interface{} "Invalid credentials"
// @Router /api/auth/v1/login [post]
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	access, refresh, err := h.service.Login(c.Context(), models.Credentials{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
	}

	resp := dto.LoginResponse{
		AccessToken:  access.Value,
		AccessExp:    access.ExpiresAt,
		RefreshToken: refresh.Value,
		RefreshExp:   refresh.ExpiresAt,
	}

	return c.JSON(resp)
}

// Logout godoc
// @Summary User logout
// @Description Invalidates the given refresh token.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.LogoutRequest true "Refresh token"
// @Success 204 "Logout successful"
// @Failure 400 {object} map[string]interface{} "Invalid request body"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/auth/v1/logout [post]
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	var req dto.LogoutRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	if err := h.service.Logout(c.Context(), req.RefreshToken); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// Refresh godoc
// @Summary Refresh tokens
// @Description Generates a new access and refresh token pair using a valid refresh token.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.RefreshRequest true "Refresh token"
// @Success 200 {object} dto.RefreshResponse "Tokens refreshed successfully"
// @Failure 400 {object} map[string]interface{} "Invalid request body"
// @Failure 401 {object} map[string]interface{} "Invalid or expired refresh token"
// @Router /api/auth/v1/refresh [post]
func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	var req dto.RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	access, refresh, err := h.service.Refresh(c.Context(), req.RefreshToken)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
	}

	resp := dto.RefreshResponse{
		AccessToken:  access.Value,
		AccessExp:    access.ExpiresAt,
		RefreshToken: refresh.Value,
		RefreshExp:   refresh.ExpiresAt,
	}

	return c.JSON(resp)
}

// Validate godoc
// @Summary Validate access token
// @Description Checks if an access token is valid and returns its claims.
// @Tags Auth
// @Accept json
// @Produce json
// @Param Authorization header string true "Access token (Bearer <token>)"
// @Success 200 {object} dto.ClaimsResponse "Token is valid"
// @Failure 400 {object} map[string]interface{} "Missing or malformed token"
// @Failure 401 {object} map[string]interface{} "Invalid or expired token"
// @Router /api/auth/v1/validate [get]
func (h *AuthHandler) Validate(c *fiber.Ctx) error {
	token := c.Get("Authorization")
	if token == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "missing access token"})
	}

	claims, err := h.service.Validate(c.Context(), token)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
	}
	resp := dto.ClaimsResponse{
		UserID:    claims.UserID,
		Email:     claims.Email,
		ExpiresAt: claims.ExpiresAt.Unix(),
		IssuedAt:  claims.IssuedAt.Unix(),
	}

	return c.JSON(resp)
}

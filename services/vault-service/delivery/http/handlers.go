package http

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"

	"vault-service/internal/domain"
)

type Service interface {
	ValidateToken(tokenStr string) (uint, error)
	Create(item *domain.VaultItem) error
	Update(item *domain.VaultItem) error
	Delete(id uint, ownerID uint) error
	GetByID(id uint, ownerID uint) (*domain.VaultItem, error)
	GetVersion(itemID uint, version int, ownerID uint) (*domain.VaultItemVersion, error)
	GetVersions(itemID uint, ownerID uint) ([]*domain.VaultItemVersion, error)
	ListByOwner(ownerID uint) ([]*domain.VaultItem, error)
	Search(ownerID uint, name string, service string, tag string, createdFrom *time.Time, createdTo *time.Time) ([]*domain.VaultItem, error)
}

type VaultHandler struct {
	svc Service
}

func NewVaultHandler(svc Service) *VaultHandler {
	return &VaultHandler{svc: svc}
}

func (h *VaultHandler) CreateItem(c *fiber.Ctx) error {
	ownerIDIface := c.Locals("owner_id")
	ownerID, ok := ownerIDIface.(uint)
	if !ok {
		return c.Status(401).JSON(fiber.Map{"error": "invalid token"})
	}

	var r createRequest
	if err := c.BodyParser(&r); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	item := &domain.VaultItem{OwnerID: ownerID, Name: r.Name, Username: r.Username, Service: r.Service, Tags: r.Tags, Secret: r.Secret, ExpiresAt: r.ExpiresAt}
	if err := h.svc.Create(item); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.Status(201).JSON(item)
}

func (h *VaultHandler) GetItems(c *fiber.Ctx) error {
	ownerIDIface := c.Locals("owner_id")
	ownerID, ok := ownerIDIface.(uint)
	if !ok {
		return c.Status(401).JSON(fiber.Map{"error": "invalid token"})
	}
	items, err := h.svc.ListByOwner(ownerID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "server error"})
	}
	return c.JSON(items)
}

func (h *VaultHandler) UpdateItem(c *fiber.Ctx) error {
	ownerIDIface := c.Locals("owner_id")
	ownerID, ok := ownerIDIface.(uint)
	if !ok {
		return c.Status(401).JSON(fiber.Map{"error": "invalid token"})
	}
	idStr := c.Params("id")
	id, _ := strconv.Atoi(idStr)

	var r updateRequest
	if err := c.BodyParser(&r); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid request"})
	}
	item := &domain.VaultItem{ID: uint(id), OwnerID: ownerID, Name: r.Name, Username: r.Username, Service: r.Service, Tags: r.Tags, Secret: r.Secret, ExpiresAt: r.ExpiresAt}
	if err := h.svc.Update(item); err != nil {
		if err == domain.ErrExpired {
			return c.Status(410).JSON(fiber.Map{"error": "expired"})
		}
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}
	return c.SendStatus(204)
}

func (h *VaultHandler) Search(c *fiber.Ctx) error {
	ownerIDIface := c.Locals("owner_id")
	ownerID, ok := ownerIDIface.(uint)
	if !ok {
		return c.Status(401).JSON(fiber.Map{"error": "invalid token"})
	}
	name := c.Query("name")
	serviceQ := c.Query("service")
	tag := c.Query("tag")
	var from *time.Time
	var to *time.Time
	if v := c.Query("created_from"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			from = &t
		}
	}
	if v := c.Query("created_to"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			to = &t
		}
	}
	res, err := h.svc.Search(ownerID, name, serviceQ, tag, from, to)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "server error"})
	}
	return c.JSON(res)
}

func (h *VaultHandler) GetItem(c *fiber.Ctx) error {
	ownerIDIface := c.Locals("owner_id")
	ownerID, ok := ownerIDIface.(uint)
	if !ok {
		return c.Status(401).JSON(fiber.Map{"error": "invalid token"})
	}
	idStr := c.Params("id")
	id, _ := strconv.Atoi(idStr)
	verStr := c.Query("version")
	if verStr != "" {
		v, _ := strconv.Atoi(verStr)
		ver, err := h.svc.GetVersion(uint(id), v, ownerID)
		if err != nil {
			if err == domain.ErrExpired {
				return c.Status(410).JSON(fiber.Map{"error": "expired"})
			}
			return c.Status(500).JSON(fiber.Map{"error": "server error"})
		}
		if ver == nil {
			return c.Status(404).JSON(fiber.Map{"error": "not found"})
		}
		return c.JSON(ver)
	}

	item, err := h.svc.GetByID(uint(id), ownerID)
	if err != nil {
		if err == domain.ErrExpired {
			return c.Status(410).JSON(fiber.Map{"error": "expired"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "server error"})
	}
	if item == nil {
		return c.Status(404).JSON(fiber.Map{"error": "not found"})
	}
	return c.JSON(item)
}

func (h *VaultHandler) GetItemsVersions(c *fiber.Ctx) error {
	ownerIDIface := c.Locals("owner_id")
	ownerID, ok := ownerIDIface.(uint)
	if !ok {
		return c.Status(401).JSON(fiber.Map{"error": "invalid token"})
	}
	idStr := c.Params("id")
	id, _ := strconv.Atoi(idStr)
	vers, err := h.svc.GetVersions(uint(id), ownerID)
	if err != nil {
		if err == domain.ErrExpired {
			return c.Status(410).JSON(fiber.Map{"error": "expired"})
		}
		return c.Status(500).JSON(fiber.Map{"error": "server error"})
	}
	return c.JSON(vers)
}

// func (h *VaultHandler) Search(c *fiber.Ctx) error {
// 	tokenStr := c.Get("Authorization")
// 	if len(tokenStr) > 7 && tokenStr[:7] == "Bearer " {
// 		tokenStr = tokenStr[7:]
// 	}
// 	ownerID, err := h.svc.ValidateToken(tokenStr)
// 	if err != nil {
// 		return c.Status(401).JSON(fiber.Map{"error": "invalid token"})
// 	}
// 	name := c.Query("name")
// 	service := c.Query("service")
// 	tag := c.Query("tag")
// 	var from *time.Time
// 	var to *time.Time
// 	if v := c.Query("created_from"); v != "" {
// 		if t, err := time.Parse(time.RFC3339, v); err == nil {
// 			from = &t
// 		}
// 	}
// 	if v := c.Query("created_to"); v != "" {
// 		if t, err := time.Parse(time.RFC3339, v); err == nil {
// 			to = &t
// 		}
// 	}
// 	res, err := h.svc.Search(ownerID, name, service, tag, from, to)
// 	if err != nil {
// 		return c.Status(500).JSON(fiber.Map{"error": "server error"})
// 	}
// 	return c.JSON(res)
// }

func (h *VaultHandler) DeleteItem(c *fiber.Ctx) error {
	ownerIDIface := c.Locals("owner_id")
	ownerID, ok := ownerIDIface.(uint)
	if !ok {
		return c.Status(401).JSON(fiber.Map{"error": "invalid token"})
	}
	idStr := c.Params("id")
	id, _ := strconv.Atoi(idStr)
	if err := h.svc.Delete(uint(id), ownerID); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "server error"})
	}
	return c.SendStatus(204)
}

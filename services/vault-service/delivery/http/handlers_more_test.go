package http

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"vault-service/internal/domain"

	"github.com/gofiber/fiber/v2"
)

// reuse mockSvc from handlers_test.go by redeclaring minimal interface implementation
type mockSvc2 struct{
    validID uint
    validateErr error
    created *domain.VaultItem
}
func (m *mockSvc2) ValidateToken(tokenStr string) (uint, error) { return m.validID, m.validateErr }
func (m *mockSvc2) Create(item *domain.VaultItem) error { m.created = item; item.ID = 77; return nil }
func (m *mockSvc2) Update(item *domain.VaultItem) error { return nil }
func (m *mockSvc2) Delete(id uint, ownerID uint) error { return nil }
func (m *mockSvc2) GetByID(id uint, ownerID uint) (*domain.VaultItem, error) { return m.created, nil }
func (m *mockSvc2) GetVersion(itemID uint, version int, ownerID uint) (*domain.VaultItemVersion, error) { return nil, nil }
func (m *mockSvc2) GetVersions(itemID uint, ownerID uint) ([]*domain.VaultItemVersion, error) { return []*domain.VaultItemVersion{{ID:1, ItemID:itemIDPlaceholder(), Version:1, Secret:"s", CreatedAt: time.Now()}}, nil }
func (m *mockSvc2) ListByOwner(ownerID uint) ([]*domain.VaultItem, error) { if m.created != nil && m.created.OwnerID == ownerID { return []*domain.VaultItem{m.created}, nil }; return nil, nil }

func (m *mockSvc2) Search(ownerID uint, name string, service string, tag string, createdFrom *time.Time, createdTo *time.Time) ([]*domain.VaultItem, error) {
    if m.created != nil && m.created.OwnerID == ownerID {
        return []*domain.VaultItem{m.created}, nil
    }
    return nil, nil
}

// helper to avoid referencing itemID constant at compile top-level
func itemIDPlaceholder() uint { return 77 }

func TestUpdateItem_BadRequestAndSuccess(t *testing.T) {
    m := &mockSvc2{validID: 5}
    h := NewVaultHandler(m)
    app := fiber.New()
    app.Use(AuthMiddleware(m))
    app.Put("/items/:id", h.UpdateItem)

    // invalid body
    req := httptest.NewRequest("PUT", "/items/77", bytes.NewReader([]byte("notjson")))
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Authorization", "Bearer t")
    resp, _ := app.Test(req)
    if resp.StatusCode != 400 { t.Fatalf("expected 400 for invalid body, got %d", resp.StatusCode) }

    // valid update
    body := map[string]interface{}{"name":"new","secret":"s2"}
    b, _ := json.Marshal(body)
    req2 := httptest.NewRequest("PUT", "/items/77", bytes.NewReader(b))
    req2.Header.Set("Content-Type", "application/json")
    req2.Header.Set("Authorization", "Bearer t")
    resp2, _ := app.Test(req2)
    if resp2.StatusCode != 204 { t.Fatalf("expected 204 for successful update, got %d", resp2.StatusCode) }
}

func TestGetItemsVersions_And_DeleteItem(t *testing.T) {
    m := &mockSvc2{validID: 6}
    h := NewVaultHandler(m)
    app := fiber.New()
    app.Use(AuthMiddleware(m))
    app.Get("/items/:id/versions", h.GetItemsVersions)
    app.Delete("/items/:id", h.DeleteItem)

    // versions
    req := httptest.NewRequest("GET", "/items/77/versions", nil)
    req.Header.Set("Authorization", "Bearer t")
    resp, _ := app.Test(req)
    if resp.StatusCode != 200 { t.Fatalf("expected 200 for versions, got %d", resp.StatusCode) }

    // delete
    req2 := httptest.NewRequest("DELETE", "/items/77", nil)
    req2.Header.Set("Authorization", "Bearer t")
    resp2, _ := app.Test(req2)
    if resp2.StatusCode != 204 { t.Fatalf("expected 204 for delete, got %d", resp2.StatusCode) }
}

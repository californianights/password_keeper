package http

import (
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"vault-service/internal/domain"

	"github.com/gofiber/fiber/v2"
)

type mockSvc struct {
	validID     uint
	validateErr error
	created     *domain.VaultItem
}

func (m *mockSvc) ValidateToken(tokenStr string) (uint, error)              { return m.validID, m.validateErr }
func (m *mockSvc) Create(item *domain.VaultItem) error                      { m.created = item; item.ID = 7; return nil }
func (m *mockSvc) Update(item *domain.VaultItem) error                      { return nil }
func (m *mockSvc) Delete(id uint, ownerID uint) error                       { return nil }
func (m *mockSvc) GetByID(id uint, ownerID uint) (*domain.VaultItem, error) { return m.created, nil }
func (m *mockSvc) GetVersion(itemID uint, version int, ownerID uint) (*domain.VaultItemVersion, error) {
	return nil, nil
}
func (m *mockSvc) GetVersions(itemID uint, ownerID uint) ([]*domain.VaultItemVersion, error) {
	return nil, nil
}
func (m *mockSvc) ListByOwner(ownerID uint) ([]*domain.VaultItem, error) {
	if m.created != nil && m.created.OwnerID == ownerID {
		return []*domain.VaultItem{m.created}, nil
	}
	return nil, nil
}

func (m *mockSvc) Search(ownerID uint, name string, service string, tag string, createdFrom *time.Time, createdTo *time.Time) ([]*domain.VaultItem, error) {
	if m.created != nil && m.created.OwnerID == ownerID {
		return []*domain.VaultItem{m.created}, nil
	}
	return nil, nil
}

func TestCreateItem_SuccessAndAuthFail(t *testing.T) {
	m := &mockSvc{validID: 3}
	h := NewVaultHandler(m)
	app := fiber.New()
	app.Use(AuthMiddleware(m))
	app.Post("/items", h.CreateItem)

	body := `{"name":"n","username":"u","service":"s","tags":["a"],"secret":"sec"}`
	req := httptest.NewRequest("POST", "/items", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer token")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app test: %v", err)
	}
	if resp.StatusCode != 201 {
		t.Fatalf("expected 201 got %d", resp.StatusCode)
	}
	b, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(b), "id") {
		t.Fatalf("unexpected body: %s", string(b))
	}

	// unauthorized
	m2 := &mockSvc{validateErr: errors.New("bad")}
	h2 := NewVaultHandler(m2)
	app2 := fiber.New()
	app2.Use(AuthMiddleware(m2))
	app2.Post("/items", h2.CreateItem)
	req2 := httptest.NewRequest("POST", "/items", strings.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")
	resp2, _ := app2.Test(req2)
	if resp2.StatusCode != 401 {
		t.Fatalf("expected 401 for missing/invalid token, got %d", resp2.StatusCode)
	}
}

func TestGetItems_ListAndGetItem(t *testing.T) {
	m := &mockSvc{validID: 4}
	h := NewVaultHandler(m)
	app := fiber.New()
	app.Use(AuthMiddleware(m))
	app.Get("/items", h.GetItems)
	app.Post("/items", h.CreateItem)

	// create one
	body := `{"name":"n","username":"u","service":"s","tags":["a"],"secret":"sec"}`
	req := httptest.NewRequest("POST", "/items", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer t")
	_, _ = app.Test(req)

	// list
	r := httptest.NewRequest("GET", "/items", nil)
	r.Header.Set("Authorization", "Bearer t")
	resp, err := app.Test(r)
	if err != nil {
		t.Fatalf("app test: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	// get item by id
	app.Get("/items/:id", h.GetItem)
	req2 := httptest.NewRequest("GET", "/items/7", nil)
	req2.Header.Set("Authorization", "Bearer t")
	resp2, err := app.Test(req2)
	if err != nil {
		t.Fatalf("app test: %v", err)
	}
	if resp2.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp2.StatusCode)
	}

	// get missing version -> 404
	app.Get("/items/:id", h.GetItem)
	// request a version that doesn't exist
	req3 := httptest.NewRequest("GET", "/items/7?version=5", nil)
	req3.Header.Set("Authorization", "Bearer t")
	resp3, _ := app.Test(req3)
	if resp3.StatusCode != 404 {
		t.Fatalf("expected 404 for missing version, got %d", resp3.StatusCode)
	}
}

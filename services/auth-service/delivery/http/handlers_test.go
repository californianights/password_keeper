package http

import (
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
)

type mockSvc struct {
	regErr     error
	loginToken string
	loginErr   error
}

func (m *mockSvc) Register(email, password string) error        { return m.regErr }
func (m *mockSvc) Login(email, password string) (string, error) { return m.loginToken, m.loginErr }

func TestHandler_Register_Success(t *testing.T) {
	// Arrange
	m := &mockSvc{regErr: nil}
	h := NewAuthHandler(m)
	app := fiber.New()
	app.Post("/register", h.Register)
	body := `{"email":"a@b.com","password":"pwd"}`

	req := httptest.NewRequest("POST", "/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	// Act
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app test: %v", err)
	}

	// Assert
	if resp.StatusCode != 201 {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}
	b, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(b), "created") {
		t.Fatalf("unexpected body: %s", string(b))
	}
}

func TestHandler_Register_BadRequest(t *testing.T) {
	// Arrange
	m := &mockSvc{regErr: nil}
	h := NewAuthHandler(m)
	app := fiber.New()
	app.Post("/register", h.Register)

	req := httptest.NewRequest("POST", "/register", strings.NewReader("not json"))
	req.Header.Set("Content-Type", "application/json")

	// Act
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app test: %v", err)
	}

	// Assert
	if resp.StatusCode != 400 {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestHandler_Login_SuccessAndUnauthorized(t *testing.T) {
	// Arrange: success
	m := &mockSvc{loginToken: "tok", loginErr: nil}
	h := NewAuthHandler(m)
	app := fiber.New()
	app.Post("/login", h.Login)
	successBody := `{"email":"x@x","password":"p"}`
	req := httptest.NewRequest("POST", "/login", strings.NewReader(successBody))
	req.Header.Set("Content-Type", "application/json")

	// Act
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app test: %v", err)
	}

	// Assert
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	// Arrange: unauthorized
	m2 := &mockSvc{loginToken: "", loginErr: errors.New("unauthorized")}
	h2 := NewAuthHandler(m2)
	app2 := fiber.New()
	app2.Post("/login", h2.Login)
	req2 := httptest.NewRequest("POST", "/login", strings.NewReader(successBody))
	req2.Header.Set("Content-Type", "application/json")

	// Act
	resp2, err := app2.Test(req2)
	if err != nil {
		t.Fatalf("app test: %v", err)
	}

	// Assert
	if resp2.StatusCode != 401 {
		t.Fatalf("expected 401, got %d", resp2.StatusCode)
	}
}

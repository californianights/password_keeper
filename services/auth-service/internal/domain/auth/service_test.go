package service

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"auth-service/internal/domain"
)

type mockRepo struct {
    findRes *domain.User
    findErr error
    created *domain.User
    createErr error
}

func (m *mockRepo) Create(u *domain.User) error {
    m.created = u
    return m.createErr
}

func (m *mockRepo) FindByEmail(email string) (*domain.User, error) {
    return m.findRes, m.findErr
}

func TestRegister_Success(t *testing.T) {
    // Arrange
    mr := &mockRepo{}
    svc := NewAuthService(mr, "secret")

    // Act
    err := svc.Register("user@example.com", "password123")

    // Assert
    if err != nil {
        t.Fatalf("expected nil error, got %v", err)
    }
    if mr.created == nil {
        t.Fatalf("expected created user, got nil")
    }
    if mr.created.Email != "user@example.com" {
        t.Fatalf("unexpected email: %s", mr.created.Email)
    }
    // password should be hashed
    if mr.created.Password == "password123" {
        t.Fatalf("password was not hashed")
    }
    if err := bcrypt.CompareHashAndPassword([]byte(mr.created.Password), []byte("password123")); err != nil {
        t.Fatalf("hashed password does not match original: %v", err)
    }
}

func TestRegister_EmptyFields(t *testing.T) {
    // Arrange
    mr := &mockRepo{}
    svc := NewAuthService(mr, "secret")

    // Act
    err := svc.Register("", "")

    // Assert
    if err == nil {
        t.Fatalf("expected error for empty fields")
    }
}

func TestLogin_Success(t *testing.T) {
    // Arrange
    pwd := "mypwd"
    h, _ := bcrypt.GenerateFromPassword([]byte(pwd), bcrypt.DefaultCost)
    mr := &mockRepo{findRes: &domain.User{ID: 10, Email: "u@e.com", Password: string(h), CreatedAt: time.Now()}}
    secret := "myjwtsecret"
    svc := NewAuthService(mr, secret)

    // Act
    tokenStr, err := svc.Login("u@e.com", pwd)

    // Assert
    if err != nil {
        t.Fatalf("expected nil error, got %v", err)
    }
    if tokenStr == "" {
        t.Fatalf("expected token string, got empty")
    }
    // validate token
    tok, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
        return []byte(secret), nil
    })
    if err != nil || !tok.Valid {
        t.Fatalf("token invalid: %v", err)
    }
}

func TestLogin_InvalidPassword(t *testing.T) {
    // Arrange
    h, _ := bcrypt.GenerateFromPassword([]byte("rightpwd"), bcrypt.DefaultCost)
    mr := &mockRepo{findRes: &domain.User{ID: 1, Email: "a@b", Password: string(h), CreatedAt: time.Now()}}
    svc := NewAuthService(mr, "s")

    // Act
    _, err := svc.Login("a@b", "wrong")

    // Assert
    if err == nil {
        t.Fatalf("expected error for wrong password")
    }
}

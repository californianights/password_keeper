package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"auth-service/internal/domain"
)

type UserRepository interface {
	Create(u *domain.User) error
	FindByEmail(email string) (*domain.User, error)
}

type AuthService struct {
	repo      UserRepository
	jwtSecret string
}

func NewAuthService(r UserRepository, jwtSecret string) *AuthService {
	return &AuthService{repo: r, jwtSecret: jwtSecret}
}

func (s *AuthService) Register(email, password string) error {
	if email == "" || password == "" {
		return errors.New("email and password required")
	}
	if u, _ := s.repo.FindByEmail(email); u != nil {
		return errors.New("user exists")
	}
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user := &domain.User{Email: email, Password: string(h), CreatedAt: time.Now()}
	return s.repo.Create(user)
}

func (s *AuthService) Login(email, password string) (string, error) {
	u, err := s.repo.FindByEmail(email)
	if err != nil || u == nil {
		return "", errors.New("invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}
	// issue JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":   u.ID,
		"email": u.Email,
		"exp":   time.Now().Add(24 * time.Hour).Unix(),
	})
	ss, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", err
	}
	return ss, nil
}

package service

import (
	"auth-service/internal/domain/models"
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

//go:generate minimock -i ProfileRepository -o ./mock -s _mock.go
type ProfileRepository interface {
	Create(ctx context.Context, u *models.User) error
	Update(ctx context.Context, id uuid.UUID, password, email string) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindByEmail(ctx context.Context, email string) (*models.User, error)
}

type ProfileService struct {
	repo ProfileRepository
}

func NewProfileService(r ProfileRepository) *ProfileService {
	return &ProfileService{repo: r}
}

func (s *ProfileService) Register(ctx context.Context, email, password string) error {
	if u, _ := s.repo.FindByEmail(ctx, email); u != nil {
		return fmt.Errorf("user with email %s already exists", email)
	}
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user := &models.User{Email: email, Password: string(h), CreatedAt: time.Now()}
	return s.repo.Create(ctx, user)
}

func (s *ProfileService) ValidateUser(ctx context.Context, email, password string) (*models.Claims, error) {
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("ProfileRepository.FindByEmail: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("User with email: %s, does not exists", email)
	}
	return &models.Claims{UserID: user.ID.String(), Email: user.Email}, nil
}

func (s *ProfileService) UpdateUser(ctx context.Context, id uuid.UUID, password, email string) error {
	if err := s.repo.Update(ctx, id, password, email); err != nil {
		return fmt.Errorf("ProfileRepository.Update: %w", err)
	}
	return nil
}

func (s *ProfileService) DeleteUser(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("ProfileRepository.Delete: %w", err)
	}
	return nil
}

package service

import (
	"auth-service/internal/domain/models"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

//go:generate minimock -i AuthRepository -o ./mock -s _mock.go
type AuthRepository interface {
	Save(ctx context.Context, token models.RefreshToken) error
	Get(ctx context.Context, value string) (*models.RefreshToken, error)
	Delete(ctx context.Context, value string) error
}

type ProfileService interface {
	ValidateUser(ctx context.Context, email, password string) (*models.Claims, error)
}

type TokenManager interface {
	GenerateAccessToken(claims *models.Claims, now time.Time) (string, error)
	GenerateRefreshToken(userID string, now time.Time) (string, error)
	ParseToken(token string) (*models.Claims, error)
}

type AuthService struct {
	repo AuthRepository
	p    ProfileService
	jwt  TokenManager
}

func NewAuthService(repo AuthRepository, p ProfileService, jwt TokenManager) *AuthService {
	return &AuthService{
		repo: repo,
		p:    p,
		jwt:  jwt,
	}
}

func (s *AuthService) Login(ctx context.Context, creds models.Credentials) (*models.AccessToken, *models.RefreshToken, error) {
	claims, err := s.p.ValidateUser(ctx, creds.Email, creds.Password)
	if err != nil {
		return nil, nil, fmt.Errorf("ProfileService.ValidateUser: %w", err)
	}

	userID, err := uuid.Parse(claims.UserID)

	if err != nil {
		return nil, nil, fmt.Errorf("uuid.Parse: %w", err)
	}

	now := time.Now()

	access, err := s.jwt.GenerateAccessToken(claims, now)

	if err != nil {
		return nil, nil, fmt.Errorf("TokenManager.GenerateAccessToken: %w", err)
	}

	accessToken := models.AccessToken{
		Value:     access,
		ExpiresAt: claims.ExpiresAt.Time,
		UserID:    userID,
	}

	refresh, err := s.jwt.GenerateRefreshToken(claims.UserID, now)

	if err != nil {
		return nil, nil, fmt.Errorf("TokenManager.GenerateRefreshToken: %w", err)
	}

	refreshToken := models.RefreshToken{
		Value:     refresh,
		UserID:    userID,
		ExpiresAt: claims.ExpiresAt.Time,
	}

	if err := s.repo.Save(ctx, refreshToken); err != nil {
		return nil, nil, fmt.Errorf("Repository.Save: %w", err)
	}

	return &accessToken, &refreshToken, nil
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	if err := s.repo.Delete(ctx, refreshToken); err != nil {
		return fmt.Errorf("Repository.Delete: %w", err)
	}
	return nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*models.AccessToken, *models.RefreshToken, error) {
	token, err := s.repo.Get(ctx, refreshToken)
	if err != nil {
		return nil, nil, fmt.Errorf("Repository.Get: %w", err)
	}

	if time.Now().After(token.ExpiresAt) {
		if err := s.repo.Delete(ctx, refreshToken); err != nil {
			return nil, nil, fmt.Errorf("Repository.Delete: %w", err)
		}
		return nil, nil, errors.New("token expired")
	}

	claims, err := s.jwt.ParseToken(token.Value)
	if err != nil {
		return nil, nil, fmt.Errorf("TokenManager.ParseToken: %w", err)
	}

	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return nil, nil, fmt.Errorf("uuid.Parse: %w", err)
	}

	now := time.Now()

	accessStr, err := s.jwt.GenerateAccessToken(claims, now)
	if err != nil {
		return nil, nil, fmt.Errorf("TokenManager.GenerateAccessToken: %w", err)
	}

	access := &models.AccessToken{
		Value:     accessStr,
		ExpiresAt: claims.ExpiresAt.Time,
		UserID:    userID,
	}

	newRefreshStr, err := s.jwt.GenerateRefreshToken(claims.UserID, now)
	if err != nil {
		return nil, nil, fmt.Errorf("TokenManager.GenerateRefreshToken: %w", err)
	}

	newRefresh := &models.RefreshToken{
		Value:     newRefreshStr,
		ExpiresAt: claims.ExpiresAt.Time,
		UserID:    userID,
	}

	if err := s.repo.Save(ctx, *newRefresh); err != nil {
		return nil, nil, fmt.Errorf("Repository.Save: %w", err)
	}

	if err := s.repo.Delete(ctx, refreshToken); err != nil {
		return nil, nil, fmt.Errorf("Repository.Delete: %w", err)
	}

	return access, newRefresh, nil
}

func (s *AuthService) Validate(ctx context.Context, accessToken string) (*models.Claims, error) {
	claims, err := s.jwt.ParseToken(accessToken)
	if err != nil {
		return nil, fmt.Errorf("TokenManager.ParseToken: %w", err)
	}

	return claims, nil
}

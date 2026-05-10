package repository

import (
	domain "auth-service/internal/domain/models"
	"auth-service/internal/infra/db/postgres"
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ProfileRepository struct {
	db *gorm.DB
}

func NewProfileRepository(db *gorm.DB) *ProfileRepository {
	return &ProfileRepository{db: db}
}

func (r *ProfileRepository) Create(ctx context.Context, u *domain.User) error {
	gu := postgres.FromDomain(u)
	if err := r.db.Create(gu).Error; err != nil {
		return err
	}
	u.ID = gu.ID
	return nil
}

func (r *ProfileRepository) Update(ctx context.Context, id uuid.UUID, password, email string) error {
	result := r.db.Model(&postgres.User{}).Where("id = ?", id).
		Updates(map[string]interface{}{
			"email":    email,
			"password": password,
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("user with id %s not found", id.String())
	}

	return nil
}

func (r *ProfileRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.Where("id = ?", id).Delete(&postgres.User{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("user with id: %s not found", id.String())
	}

	return nil
}

func (r *ProfileRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var gu postgres.User
	if err := r.db.Where("email = ?", email).First(&gu).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}

	u := gu.ToDomain()
	return u, nil
}

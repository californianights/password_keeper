package postgres

import (
	domain "auth-service/internal/domain/models"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	Email     string    `gorm:"type:varchar(255);uniqueIndex;not null"`
	Password  string    `gorm:"type:varchar(255);not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (g *User) ToDomain() *domain.User {
	return &domain.User{ID: g.ID, Email: g.Email, Password: g.Password}
}

func FromDomain(u *domain.User) *User {
	return &User{ID: u.ID, Email: u.Email, Password: u.Password, CreatedAt: u.CreatedAt}
}

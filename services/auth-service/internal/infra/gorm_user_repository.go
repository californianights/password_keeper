package infra

import (
	"errors"

	"gorm.io/gorm"

	"auth-service/internal/domain"
)

type User struct {
	ID        uint   `gorm:"primaryKey;autoIncrement"`
	Email     string `gorm:"uniqueIndex;size:255;not null"`
	Password  string `gorm:"size:255;not null"`
	CreatedAt int64
}

func (g *User) toDomain() *domain.User {
	return &domain.User{ID: g.ID, Email: g.Email, Password: g.Password}
}

func fromDomain(u *domain.User) *User {
	return &User{ID: u.ID, Email: u.Email, Password: u.Password, CreatedAt: u.CreatedAt.Unix()}
}

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(u *domain.User) error {
	gu := fromDomain(u)
	if err := r.db.Create(gu).Error; err != nil {
		return err
	}
	u.ID = gu.ID
	return nil
}

func (r *UserRepository) FindByEmail(email string) (*domain.User, error) {
	var gu User
	if err := r.db.Where("email = ?", email).First(&gu).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	d := gu.toDomain()
	return d, nil
}

func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&User{})
}

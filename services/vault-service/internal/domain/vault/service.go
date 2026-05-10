package vault

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"vault-service/internal/domain"
)

//go:generate minimock -i VaultRepository -o ./mock -s _mock.go
type VaultRepository interface {
	Create(item *domain.VaultItem) error
	UpdateMetadata(item *domain.VaultItem) error
	Delete(id uint, ownerID uint) error
	GetByID(id uint, ownerID uint) (*domain.VaultItem, error)
	ListByOwner(ownerID uint) ([]*domain.VaultItem, error)

	CreateVersion(v *domain.VaultItemVersion) error
	GetVersions(itemID uint, ownerID uint) ([]*domain.VaultItemVersion, error)
	GetVersion(itemID uint, version int, ownerID uint) (*domain.VaultItemVersion, error)

	Search(ownerID uint, name string, service string, tag string, createdFrom *time.Time, createdTo *time.Time) ([]*domain.VaultItem, error)
}

type VaultService struct {
	repo      VaultRepository
	jwtSecret string
}

func NewVaultService(r VaultRepository, jwtSecret string) *VaultService {
	return &VaultService{repo: r, jwtSecret: jwtSecret}
}

func (s *VaultService) ValidateToken(tokenStr string) (uint, error) {
	t, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) { return []byte(s.jwtSecret), nil })
	if err != nil || !t.Valid {
		return 0, errors.New("invalid token")
	}
	claims, ok := t.Claims.(jwt.MapClaims)
	if !ok {
		return 0, errors.New("invalid token claims")
	}
	sub, ok := claims["sub"].(float64)
	if !ok {
		return 0, errors.New("invalid subject")
	}
	return uint(sub), nil
}

func (s *VaultService) Create(item *domain.VaultItem) error {
	if item.OwnerID == 0 || item.Name == "" || item.Secret == "" {
		return errors.New("invalid item")
	}
	item.CreatedAt = time.Now()
	if err := s.repo.Create(item); err != nil {
		return err
	}
	v := &domain.VaultItemVersion{ItemID: item.ID, Version: 1, Secret: item.Secret, CreatedAt: time.Now()}
	if err := s.repo.CreateVersion(v); err != nil {
		return err
	}
	return nil
}

func (s *VaultService) Update(item *domain.VaultItem) error {
	if item.ID == 0 || item.OwnerID == 0 {
		return errors.New("invalid item")
	}
	if err := s.repo.UpdateMetadata(item); err != nil {
		return err
	}
	if item.Secret != "" {
		versions, err := s.repo.GetVersions(item.ID, item.OwnerID)
		if err != nil {
			return err
		}
		next := 1
		if len(versions) > 0 {
			next = versions[0].Version + 1
		}
		v := &domain.VaultItemVersion{ItemID: item.ID, Version: next, Secret: item.Secret, CreatedAt: time.Now()}
		if err := s.repo.CreateVersion(v); err != nil {
			return err
		}
	}
	return nil
}

func (s *VaultService) Delete(id uint, ownerID uint) error {
	return s.repo.Delete(id, ownerID)
}

func (s *VaultService) GetByID(id uint, ownerID uint) (*domain.VaultItem, error) {
	it, err := s.repo.GetByID(id, ownerID)
	if err != nil || it == nil {
		return it, err
	}
	if it.ExpiresAt != nil && time.Now().After(*it.ExpiresAt) {
		return nil, domain.ErrExpired
	}
	return it, nil
}

func (s *VaultService) GetVersion(itemID uint, version int, ownerID uint) (*domain.VaultItemVersion, error) {
	it, err := s.repo.GetByID(itemID, ownerID)
	if err != nil || it == nil {
		return nil, err
	}
	if it.ExpiresAt != nil && time.Now().After(*it.ExpiresAt) {
		return nil, domain.ErrExpired
	}
	return s.repo.GetVersion(itemID, version, ownerID)
}

func (s *VaultService) GetVersions(itemID uint, ownerID uint) ([]*domain.VaultItemVersion, error) {
	it, err := s.repo.GetByID(itemID, ownerID)
	if err != nil || it == nil {
		return nil, err
	}
	if it.ExpiresAt != nil && time.Now().After(*it.ExpiresAt) {
		return nil, domain.ErrExpired
	}
	return s.repo.GetVersions(itemID, ownerID)
}

func (s *VaultService) ListByOwner(ownerID uint) ([]*domain.VaultItem, error) {
	return s.repo.ListByOwner(ownerID)
}

func (s *VaultService) Search(ownerID uint, name string, service string, tag string, createdFrom *time.Time, createdTo *time.Time) ([]*domain.VaultItem, error) {
	return s.repo.Search(ownerID, name, service, tag, createdFrom, createdTo)
}

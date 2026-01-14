package infrastructure

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"

	"vault-service/internal/domain"
)

// JSONStringSlice is a helper type to marshal/unmarshal []string into JSONB.
type JSONStringSlice []string

func (j *JSONStringSlice) Scan(src interface{}) error {
	if src == nil {
		*j = nil
		return nil
	}
	var b []byte
	switch s := src.(type) {
	case string:
		b = []byte(s)
	case []byte:
		b = s
	default:
		return fmt.Errorf("unsupported tags type: %T", src)
	}
	return json.Unmarshal(b, j)
}

func (j JSONStringSlice) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

type Vault struct {
	ID        uint           `gorm:"primaryKey;autoIncrement"`
	OwnerID   uint           `gorm:"index;not null"`
	Name      string         `gorm:"size:255;not null"`
	Username  string         `gorm:"size:255"`
	Service   string         `gorm:"size:255"`
	Tags      datatypes.JSON `gorm:"type:jsonb"`
	ExpiresAt *int64
	CreatedAt int64
}

type VaultVersion struct {
	ID        uint   `gorm:"primaryKey;autoIncrement"`
	ItemID    uint   `gorm:"index;not null"`
	Version   int    `gorm:"not null"`
	Secret    string `gorm:"type:text;not null"`
	CreatedAt int64
}

func (g *Vault) toDomain(latestSecret string) *domain.VaultItem {
	var tags []string
	if len(g.Tags) > 0 {
		_ = json.Unmarshal(g.Tags, &tags) // ignore error, empty slice on fail
	}
	var expires *time.Time
	if g.ExpiresAt != nil {
		t := time.Unix(*g.ExpiresAt, 0)
		expires = &t
	}
	return &domain.VaultItem{ID: g.ID, OwnerID: g.OwnerID, Name: g.Name, Username: g.Username, Service: g.Service, Tags: tags, Secret: latestSecret, ExpiresAt: expires, CreatedAt: time.Unix(g.CreatedAt, 0)}
}

func fromDomain(v *domain.VaultItem) (*Vault, JSONStringSlice) {
	var tags JSONStringSlice = v.Tags
	var js datatypes.JSON
	if tags != nil {
		b, _ := json.Marshal(tags)
		js = datatypes.JSON(b)
	}
	var expires *int64
	if v.ExpiresAt != nil {
		e := v.ExpiresAt.Unix()
		expires = &e
	}
	return &Vault{ID: v.ID, OwnerID: v.OwnerID, Name: v.Name, Username: v.Username, Service: v.Service, Tags: js, ExpiresAt: expires, CreatedAt: v.CreatedAt.Unix()}, tags
}

type VaultRepository struct{ db *gorm.DB }

func NewVaultRepository(db *gorm.DB) *VaultRepository {
	return &VaultRepository{db: db}
}

func (r *VaultRepository) Create(item *domain.VaultItem) error {
	gv, _ := fromDomain(item)
	if err := r.db.Create(gv).Error; err != nil {
		return err
	}
	item.ID = gv.ID
	return nil
}

// UpdateMetadata updates non-secret metadata fields on the vault item.
func (r *VaultRepository) UpdateMetadata(item *domain.VaultItem) error {
	gv, _ := fromDomain(item)
	// We only update metadata columns, not secret
	updates := map[string]interface{}{
		"name":       gv.Name,
		"username":   gv.Username,
		"service":    gv.Service,
		"tags":       gv.Tags,
		"expires_at": gv.ExpiresAt,
	}
	return r.db.Model(&Vault{}).Where("id = ? AND owner_id = ?", item.ID, item.OwnerID).Updates(updates).Error
}

func (r *VaultRepository) Delete(id uint, ownerID uint) error {
	if err := r.db.Where("id = ? AND owner_id = ?", id, ownerID).Delete(&Vault{}).Error; err != nil {
		return err
	}
	// delete versions as well
	if err := r.db.Where("item_id = ?", id).Delete(&VaultVersion{}).Error; err != nil {
		return err
	}
	return nil
}

func (r *VaultRepository) GetByID(id uint, ownerID uint) (*domain.VaultItem, error) {
	var gv Vault
	if err := r.db.Where("id = ? AND owner_id = ?", id, ownerID).First(&gv).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	// get latest version
	var v VaultVersion
	if err := r.db.Where("item_id = ?", id).Order("version DESC").First(&v).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return gv.toDomain(v.Secret), nil
}

func (r *VaultRepository) ListByOwner(ownerID uint) ([]*domain.VaultItem, error) {
	var rows []Vault
	if err := r.db.Where("owner_id = ?", ownerID).Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make([]*domain.VaultItem, 0, len(rows))
	for _, g := range rows {
		// fetch latest version per item
		var v VaultVersion
		if err := r.db.Where("item_id = ?", g.ID).Order("version DESC").First(&v).Error; err != nil {
			// if no version found, skip
			continue
		}
		res = append(res, g.toDomain(v.Secret))
	}
	return res, nil
}

func (r *VaultRepository) CreateVersion(v *domain.VaultItemVersion) error {
	gv := &VaultVersion{ItemID: v.ItemID, Version: v.Version, Secret: v.Secret, CreatedAt: v.CreatedAt.Unix()}
	if err := r.db.Create(gv).Error; err != nil {
		return err
	}
	v.ID = gv.ID
	return nil
}

func (r *VaultRepository) GetVersions(itemID uint, ownerID uint) ([]*domain.VaultItemVersion, error) {
	// ensure ownership
	var g Vault
	if err := r.db.Where("id = ? AND owner_id = ?", itemID, ownerID).First(&g).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	var rows []VaultVersion
	if err := r.db.Where("item_id = ?", itemID).Order("version DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make([]*domain.VaultItemVersion, 0, len(rows))
	for _, rv := range rows {
		res = append(res, &domain.VaultItemVersion{ID: rv.ID, ItemID: rv.ItemID, Version: rv.Version, Secret: rv.Secret, CreatedAt: time.Unix(rv.CreatedAt, 0)})
	}
	return res, nil
}

func (r *VaultRepository) GetVersion(itemID uint, version int, ownerID uint) (*domain.VaultItemVersion, error) {
	// ensure ownership
	var g Vault
	if err := r.db.Where("id = ? AND owner_id = ?", itemID, ownerID).First(&g).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	var v VaultVersion
	if err := r.db.Where("item_id = ? AND version = ?", itemID, version).First(&v).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &domain.VaultItemVersion{ID: v.ID, ItemID: v.ItemID, Version: v.Version, Secret: v.Secret, CreatedAt: time.Unix(v.CreatedAt, 0)}, nil
}

func (r *VaultRepository) Search(ownerID uint, name, service, tag string, createdFrom, createdTo *time.Time) ([]*domain.VaultItem, error) {
	db := r.db.Model(&Vault{}).Where("owner_id = ?", ownerID)

	if name != "" {
		db = db.Where("LOWER(name) LIKE LOWER(?)", "%"+name+"%")
	}
	if service != "" {
		db = db.Where("LOWER(service) LIKE LOWER(?)", "%"+service+"%")
	}
	if tag != "" {
		// use JSON substring match compatible with SQLite and Postgres string compare
		db = db.Where("tags LIKE ?", "%\""+tag+"\"%")
	}
	if createdFrom != nil {
		db = db.Where("created_at >= ?", createdFrom.Unix())
	}
	if createdTo != nil {
		db = db.Where("created_at <= ?", createdTo.Unix())
	}

	var rows []Vault
	if err := db.Find(&rows).Error; err != nil {
		return nil, err
	}

	res := make([]*domain.VaultItem, 0, len(rows))
	for _, g := range rows {
		var v VaultVersion
		err := r.db.Where("item_id = ?", g.ID).Order("version DESC").First(&v).Error
		secret := ""
		if err == nil {
			secret = v.Secret
		}
		res = append(res, g.toDomain(secret))
	}
	return res, nil
}

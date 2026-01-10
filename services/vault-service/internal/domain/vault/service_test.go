package vault

import (
	"errors"
	"testing"
	"time"

	"vault-service/internal/domain"

	"github.com/golang-jwt/jwt/v5"
)

type mockRepo struct {
    createdItem *domain.VaultItem
    versions    map[uint][]*domain.VaultItemVersion
    lastDeleted struct{ id, owner uint }
}

func (m *mockRepo) Create(item *domain.VaultItem) error {
    item.ID = 100
    m.createdItem = item
    return nil
}
func (m *mockRepo) UpdateMetadata(item *domain.VaultItem) error { return nil }
func (m *mockRepo) Delete(id uint, ownerID uint) error { m.lastDeleted.id = id; m.lastDeleted.owner = ownerID; return nil }
func (m *mockRepo) GetByID(id uint, ownerID uint) (*domain.VaultItem, error) {
    if m.createdItem != nil && m.createdItem.ID == id && m.createdItem.OwnerID == ownerID {
        return m.createdItem, nil
    }
    return nil, nil
}
func (m *mockRepo) ListByOwner(ownerID uint) ([]*domain.VaultItem, error) {
    if m.createdItem != nil && m.createdItem.OwnerID == ownerID {
        return []*domain.VaultItem{m.createdItem}, nil
    }
    return nil, nil
}
func (m *mockRepo) CreateVersion(v *domain.VaultItemVersion) error {
    if m.versions == nil { m.versions = map[uint][]*domain.VaultItemVersion{} }
    m.versions[v.ItemID] = append([]*domain.VaultItemVersion{v}, m.versions[v.ItemID]...)
    return nil
}
func (m *mockRepo) GetVersions(itemID uint, ownerID uint) ([]*domain.VaultItemVersion, error) {
    return m.versions[itemID], nil
}
func (m *mockRepo) GetVersion(itemID uint, version int, ownerID uint) (*domain.VaultItemVersion, error) {
    vs := m.versions[itemID]
    for _, v := range vs {
        if v.Version == version { return v, nil }
    }
    return nil, nil
}
func (m *mockRepo) Search(ownerID uint, name string, service string, tag string, createdFrom *time.Time, createdTo *time.Time) ([]*domain.VaultItem, error) { return nil, nil }

func TestValidateToken_Success(t *testing.T) {
    // Arrange
    mr := &mockRepo{}
    secret := "s"
    svc := NewVaultService(mr, secret)
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": float64(7)})
    ts, _ := token.SignedString([]byte(secret))

    // Act
    id, err := svc.ValidateToken(ts)

    // Assert
    if err != nil { t.Fatalf("expected nil err, got %v", err) }
    if id != 7 { t.Fatalf("unexpected id: %d", id) }
}

func TestCreate_SuccessAndInvalid(t *testing.T) {
    // Arrange
    mr := &mockRepo{}
    svc := NewVaultService(mr, "s")

    // Act invalid
    err := svc.Create(&domain.VaultItem{})
    if err == nil { t.Fatalf("expected error for invalid item") }

    // Act valid
    now := time.Now()
    it := &domain.VaultItem{OwnerID: 5, Name: "n", Secret: "sec", CreatedAt: now}
    err = svc.Create(it)

    // Assert
    if err != nil { t.Fatalf("expected nil err, got %v", err) }
    if it.ID == 0 { t.Fatalf("expected id assigned") }
}

func TestUpdate_AddsVersion(t *testing.T) {
    mr := &mockRepo{}
    svc := NewVaultService(mr, "s")
    // create an item first
    it := &domain.VaultItem{OwnerID: 2, Name: "x", Secret: "s1", CreatedAt: time.Now()}
    _ = svc.Create(it)

    // prepare update with new secret
    it.Secret = "s2"
    it.ID = 100
    if err := svc.Update(it); err != nil { t.Fatalf("update failed: %v", err) }
    vs, _ := mr.GetVersions(it.ID, it.OwnerID)
    if len(vs) == 0 { t.Fatalf("expected versions created") }
}

func TestGetByID_ExpiredAndListDelete(t *testing.T) {
    mr := &mockRepo{}
    svc := NewVaultService(mr, "s")
    now := time.Now()
    // create item with past expiry
    ex := now.Add(-time.Hour)
    it := &domain.VaultItem{OwnerID: 9, Name: "a", Secret: "s", CreatedAt: now, ExpiresAt: &ex}
    _ = svc.Create(it)

    // GetByID should return expired when expiry set in repo's item
    mr.createdItem.ExpiresAt = &ex
    _, err := svc.GetByID(mr.createdItem.ID, mr.createdItem.OwnerID)
    if !errors.Is(err, domain.ErrExpired) { t.Fatalf("expected ErrExpired, got %v", err) }

    // ListByOwner
    mr.createdItem.ExpiresAt = nil
    items, err := svc.ListByOwner(mr.createdItem.OwnerID)
    if err != nil { t.Fatalf("list failed: %v", err) }
    if len(items) == 0 { t.Fatalf("expected items") }

    // Delete
    if err := svc.Delete(mr.createdItem.ID, mr.createdItem.OwnerID); err != nil { t.Fatalf("delete failed: %v", err) }
    if mr.lastDeleted.id != mr.createdItem.ID { t.Fatalf("delete not recorded") }
}

func TestGetVersionAndVersions(t *testing.T) {
    mr := &mockRepo{}
    svc := NewVaultService(mr, "s")
    it := &domain.VaultItem{OwnerID: 3, Name: "v", Secret: "a", CreatedAt: time.Now()}
    _ = svc.Create(it)
    // create versions
    _ = mr.CreateVersion(&domain.VaultItemVersion{ItemID: it.ID, Version: 1, Secret: "a", CreatedAt: time.Now()})
    _ = mr.CreateVersion(&domain.VaultItemVersion{ItemID: it.ID, Version: 2, Secret: "b", CreatedAt: time.Now()})

    vs, err := svc.GetVersions(it.ID, it.OwnerID)
    if err != nil { t.Fatalf("get versions failed: %v", err) }
    if len(vs) < 2 { t.Fatalf("expected at least 2 versions, got %d", len(vs)) }

    v, err := svc.GetVersion(it.ID, 1, it.OwnerID)
    if err != nil { t.Fatalf("get version failed: %v", err) }
    if v == nil || v.Version != 1 { t.Fatalf("unexpected version: %+v", v) }
}

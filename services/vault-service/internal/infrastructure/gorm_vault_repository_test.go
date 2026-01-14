package infrastructure

import (
	"testing"
	"time"

	"vault-service/internal/domain"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func openMemoryDB(t *testing.T) *gorm.DB {
    db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
    if err != nil {
        t.Fatalf("open sqlite: %v", err)
    }
    if err := db.AutoMigrate(&Vault{}, &VaultVersion{}); err != nil {
        t.Fatalf("migrate: %v", err)
    }
    return db
}

func TestRepository_CreateAndGetByID(t *testing.T) {
    db := openMemoryDB(t)
    repo := NewVaultRepository(db)

    it := &domain.VaultItem{OwnerID: 11, Name: "n", Secret: "sec", CreatedAt: time.Now()}
    if err := repo.Create(it); err != nil { t.Fatalf("create: %v", err) }
    if it.ID == 0 { t.Fatalf("expected id set") }

    v := &domain.VaultItemVersion{ItemID: it.ID, Version: 1, Secret: it.Secret, CreatedAt: time.Now()}
    if err := repo.CreateVersion(v); err != nil { t.Fatalf("create version: %v", err) }

    got, err := repo.GetByID(it.ID, it.OwnerID)
    if err != nil { t.Fatalf("getbyid: %v", err) }
    if got == nil || got.Secret != it.Secret { t.Fatalf("unexpected item: %+v", got) }
}

func TestRepository_ListAndVersions(t *testing.T) {
    db := openMemoryDB(t)
    repo := NewVaultRepository(db)

    it := &domain.VaultItem{OwnerID: 22, Name: "n2", Secret: "s", CreatedAt: time.Now()}
    if err := repo.Create(it); err != nil { t.Fatalf("create: %v", err) }
    if err := repo.CreateVersion(&domain.VaultItemVersion{ItemID: it.ID, Version: 1, Secret: "s", CreatedAt: time.Now()}); err != nil { t.Fatalf("create ver: %v", err) }

    list, err := repo.ListByOwner(it.OwnerID)
    if err != nil { t.Fatalf("list: %v", err) }
    if len(list) == 0 { t.Fatalf("expected list items") }

    vs, err := repo.GetVersions(it.ID, it.OwnerID)
    if err != nil { t.Fatalf("get versions: %v", err) }
    if len(vs) == 0 { t.Fatalf("expected versions") }

    v, err := repo.GetVersion(it.ID, 1, it.OwnerID)
    if err != nil { t.Fatalf("get version: %v", err) }
    if v == nil || v.Version != 1 { t.Fatalf("unexpected version") }
}

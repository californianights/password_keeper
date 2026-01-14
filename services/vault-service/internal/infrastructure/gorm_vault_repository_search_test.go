package infrastructure

import (
	"testing"
	"time"

	"vault-service/internal/domain"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func openMemoryDB2(t *testing.T) *gorm.DB {
    db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
    if err != nil { t.Fatalf("open sqlite: %v", err) }
    if err := db.AutoMigrate(&Vault{}, &VaultVersion{}); err != nil { t.Fatalf("migrate: %v", err) }
    return db
}

func TestRepository_Search_Filters(t *testing.T) {
    db := openMemoryDB2(t)
    repo := NewVaultRepository(db)

    now := time.Now()
    // create several items
    items := []*domain.VaultItem{
        {OwnerID: 1, Name: "gmail", Service: "email", Tags: []string{"personal"}, Secret: "s1", CreatedAt: now.Add(-48*time.Hour)},
        {OwnerID: 1, Name: "work slack", Service: "chat", Tags: []string{"work"}, Secret: "s2", CreatedAt: now.Add(-24*time.Hour)},
        {OwnerID: 1, Name: "bank", Service: "finance", Tags: []string{"sensitive"}, Secret: "s3", CreatedAt: now},
    }
    for _, it := range items {
            if err := repo.Create(it); err != nil { t.Fatalf("create: %v", err) }
            if err := repo.CreateVersion(&domain.VaultItemVersion{ItemID: it.ID, Version: 1, Secret: it.Secret, CreatedAt: time.Now()}); err != nil { t.Fatalf("create ver: %v", err) }
    }

    // search by name
    res, err := repo.Search(1, "gmail", "", "", nil, nil)
    if err != nil { t.Fatalf("search name: %v", err) }
    if len(res) != 1 { t.Fatalf("expected 1 result for name, got %d", len(res)) }

    // search by service
    res2, _ := repo.Search(1, "", "chat", "", nil, nil)
    if len(res2) != 1 { t.Fatalf("expected 1 result for service, got %d", len(res2)) }

    // search by tag
    res3, _ := repo.Search(1, "", "", "work", nil, nil)
    if len(res3) != 1 { t.Fatalf("expected 1 result for tag, got %d", len(res3)) }

    // search by date range
    from := now.Add(-36 * time.Hour)
    to := now.Add(12 * time.Hour)
    res4, _ := repo.Search(1, "", "", "", &from, &to)
    if len(res4) != 2 { t.Fatalf("expected 2 results for date range, got %d", len(res4)) }
}

func TestRepository_UpdateMetadata(t *testing.T) {
    db := openMemoryDB2(t)
    repo := NewVaultRepository(db)
    it := &domain.VaultItem{OwnerID: 8, Name: "old", Service: "s", CreatedAt: time.Now(), Secret: "x"}
    if err := repo.Create(it); err != nil { t.Fatalf("create: %v", err) }
    // create a version so GetByID returns value
    if err := repo.CreateVersion(&domain.VaultItemVersion{ItemID: it.ID, Version: 1, Secret: it.Secret, CreatedAt: time.Now()}); err != nil { t.Fatalf("create ver: %v", err) }

    // update metadata
    it.Name = "newname"
    it.Username = "user"
    if err := repo.UpdateMetadata(it); err != nil { t.Fatalf("update metadata: %v", err) }

    got, _ := repo.GetByID(it.ID, it.OwnerID)
    if got == nil || got.Name != "newname" { t.Fatalf("expected updated name, got %+v", got) }
}

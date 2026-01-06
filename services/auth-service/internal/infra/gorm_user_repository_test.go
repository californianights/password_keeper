package infra

import (
	"testing"
	"time"

	"auth-service/internal/domain"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func openMemoryDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed open sqlite: %v", err)
	}
	if err := Migrate(db); err != nil {
		t.Fatalf("migrate failed: %v", err)
	}
	return db
}

func TestRepository_CreateAndFind(t *testing.T) {
	// Arrange
	db := openMemoryDB(t)
	repo := NewUserRepository(db)
	u := &domain.User{Email: "r@e.com", Password: "hashed", CreatedAt: time.Now()}

	// Act
	if err := repo.Create(u); err != nil {
		t.Fatalf("create failed: %v", err)
	}

	// Assert
	if u.ID == 0 {
		t.Fatalf("expected ID assigned, got 0")
	}
	found, err := repo.FindByEmail("r@e.com")
	if err != nil {
		t.Fatalf("find failed: %v", err)
	}
	if found == nil || found.Email != "r@e.com" {
		t.Fatalf("unexpected find result: %+v", found)
	}
}

func TestRepository_Find_NotFound(t *testing.T) {
	// Arrange
	db := openMemoryDB(t)
	repo := NewUserRepository(db)

	// Act
	found, err := repo.FindByEmail("missing@example.com")

	// Assert
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if found != nil {
		t.Fatalf("expected nil user when not found, got %+v", found)
	}
}

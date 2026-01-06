package infra

import (
	"regexp"
	"testing"
	"time"

	"auth-service/internal/domain"

	"github.com/DATA-DOG/go-sqlmock"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func openMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, func()) {
    db, mock, err := sqlmock.New()
    if err != nil {
        t.Fatalf("failed to open sqlmock: %v", err)
    }
    gdb, err := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{})
    if err != nil {
        mock.ExpectClose()
        t.Fatalf("failed to open gorm with sqlmock: %v", err)
    }
    closeFn := func() {
        _ = db.Close()
    }
    return gdb, mock, closeFn
}

func TestRepository_Create_WithSQLMock(t *testing.T) {
    // Arrange
    gdb, mock, closeFn := openMockDB(t)
    defer closeFn()
    repo := NewUserRepository(gdb)
    now := time.Now()
    u := &domain.User{Email: "m@e.com", Password: "h", CreatedAt: now}

        mock.ExpectBegin()
        mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "users" ("email","password","created_at") VALUES ($1,$2,$3) RETURNING "id"`)).
            WithArgs(u.Email, u.Password, sqlmock.AnyArg()).
            WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
        mock.ExpectCommit()

    // Act
    if err := repo.Create(u); err != nil {
        t.Fatalf("create failed: %v", err)
    }

    // Assert
    if u.ID == 0 {
        t.Fatalf("expected ID assigned, got 0")
    }
    if err := mock.ExpectationsWereMet(); err != nil {
        t.Fatalf("unmet expectations: %v", err)
    }
}

func TestRepository_FindByEmail_WithSQLMock(t *testing.T) {
    // Arrange
    gdb, mock, closeFn := openMockDB(t)
    defer closeFn()
    repo := NewUserRepository(gdb)

    // Expect query with email arg and return a single row
    rows := sqlmock.NewRows([]string{"id", "email", "password", "created_at"}).AddRow(2, "f@e.com", "hpass", time.Now().Unix())
        // allow any LIMIT placeholder (GORM may use $1 or $2 for limit)
        mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE email = $1 ORDER BY "users"."id" LIMIT `) + `\$[0-9]+`).
            WithArgs("f@e.com", sqlmock.AnyArg()).
            WillReturnRows(rows)

    // Act
    found, err := repo.FindByEmail("f@e.com")
    if err != nil {
        t.Fatalf("find failed: %v", err)
    }

    // Assert
    if found == nil || found.Email != "f@e.com" {
        t.Fatalf("unexpected result: %+v", found)
    }
    if err := mock.ExpectationsWereMet(); err != nil {
        t.Fatalf("unmet expectations: %v", err)
    }
}

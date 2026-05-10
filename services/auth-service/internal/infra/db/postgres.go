package db

import (
	"context"
	"database/sql"
	"log"

	"github.com/pressly/goose/v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewPostgresClient(ctx context.Context, dsn string) (*gorm.DB, error) {
	client, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return client, nil
}

func RunMigrations(db *sql.DB) {
	if err := goose.Up(db, "migrations"); err != nil {
		log.Fatalf("goose migration failed: %v", err)
	}
}

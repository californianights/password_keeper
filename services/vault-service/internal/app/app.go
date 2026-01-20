package app

import (
	"database/sql"
	"fmt"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"vault-service/delivery/http"
	service "vault-service/internal/domain/vault"
	infra "vault-service/internal/infrastructure"
	"vault-service/internal/infrastructure/config"
	migrations "vault-service/internal/infrastructure/db"

	_ "github.com/lib/pq"
)

type App struct {
	Server *HttpServer
	Config *config.Config
}

func NewApp(configPath string) (*App, error) {
	cfg, err := config.LoadConfig(configPath)

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=UTC",
		cfg.Database.Host, os.ExpandEnv(cfg.Database.User), os.ExpandEnv(cfg.Database.Password), os.ExpandEnv(cfg.Database.DBName), cfg.Database.Port)

	sqldb, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	migrations.RunMigrations(sqldb)

	repo := infra.NewVaultRepository(db)
	svc := service.NewVaultService(repo, cfg.JWT.SecretEnv)
	handler := http.NewVaultHandler(svc)

	server := NewHttpServer()

	http.SetupRoutes(server.App(), handler)

	return &App{Server: server, Config: cfg}, nil
}

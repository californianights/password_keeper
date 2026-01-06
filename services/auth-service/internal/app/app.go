package app

import (
	"auth-service/delivery/http"
	service "auth-service/internal/domain/auth"
	"auth-service/internal/infra"
	"auth-service/internal/infra/config"
	"database/sql"
	"fmt"
	"os"

	_ "github.com/lib/pq"

	migrations "auth-service/internal/infra/db"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type App struct {
	Server *HttpServer
	Config *config.Config
}

func NewApp(configPath string) (*App, error) {
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return nil, err
	}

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

	repo := infra.NewUserRepository(db)
	svc := service.NewAuthService(repo, os.Getenv(cfg.JWT.SecretEnv))
	handler := http.NewAuthHandler(svc)

	server := NewHttpServer()
	http.SetupRoutes(server.App(), handler)

	return &App{Server: server, Config: cfg}, nil
}

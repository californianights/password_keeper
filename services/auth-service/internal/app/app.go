package app

import (
	auth_http "auth-service/delivery/auth/http"
	profile_http "auth-service/delivery/profile/http"
	auth_repository "auth-service/internal/domain/auth/repository"
	auth_service "auth-service/internal/domain/auth/service"
	pg_repository "auth-service/internal/domain/profile/repository"
	profile_service "auth-service/internal/domain/profile/service"
	"auth-service/internal/infra/config"
	"auth-service/internal/infra/db"
	jwtmanager "auth-service/internal/infra/jwt"
	"context"
	"fmt"
)

type App struct {
	Server *HttpServer
	Config *config.Config
}

func NewApp(configPath string) (*App, error) {
	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		return nil, fmt.Errorf("config.LoadConfig %w", err)
	}

	redis_ctx, redis_cancel := context.WithTimeout(context.Background(), cfg.RedisClient.Timeout)
	defer redis_cancel()

	clientCfg := db.Config{
		Addr:     cfg.RedisClient.Addr,
		Password: cfg.RedisClient.Password,
		DB:       cfg.RedisClient.DB,
		Timeout:  cfg.RedisClient.Timeout,
	}

	redisClient, err := db.NewRedisClient(redis_ctx, clientCfg)
	if err != nil {
		return nil, err
	}

	postgresCtx, pg_cancel := context.WithTimeout(context.Background(), cfg.PostgresClient.Timeout)
	defer pg_cancel()

	postgresDb, err := db.NewPostgresClient(postgresCtx, cfg.MakeDSN())

	postgres_repo := pg_repository.NewProfileRepository(postgresDb)

	redis_repo := auth_repository.NewRedisRepository(redisClient)
	jwtManager, err := jwtmanager.NewJWTManager(
		cfg.JWTManager.PrivatePemPath,
		cfg.JWTManager.PublicPemPath,
		cfg.JWTManager.AccessTTL,
		cfg.JWTManager.RefreshTTL,
	)
	if err != nil {
		return nil, err
	}
	profileService := profile_service.NewProfileService(postgres_repo)
	profile_handler := profile_http.NewProfileHandler(profileService)

	authService := auth_service.NewAuthService(redis_repo, profileService, jwtManager)
	auth_handler := auth_http.NewAuthHandler(authService)

	server := NewHttpServer()
	auth_http.SetupRoutes(server.App(), auth_handler)
	profile_http.SetupRoutes(server.App(), profile_handler)

	return &App{Server: server, Config: cfg}, nil
}

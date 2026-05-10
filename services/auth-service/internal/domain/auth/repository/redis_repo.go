package repository

import (
	"auth-service/internal/domain/models"
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type RedisRepository struct {
	db *redis.Client
}

func NewRedisRepository(db *redis.Client) *RedisRepository {
	return &RedisRepository{
		db: db,
	}
}

func (r *RedisRepository) Save(ctx context.Context, token models.RefreshToken) error {
	ttl := time.Until(token.ExpiresAt)

	if err := r.db.Set(ctx, token.Value, token.UserID, ttl).Err(); err != nil {
		return err
	}
	return nil
}

func (r *RedisRepository) Get(ctx context.Context, value string) (*models.RefreshToken, error) {
	userID, err := r.db.Get(ctx, value).Result()

	if err == redis.Nil {
		return nil, errors.New("refresh token not found")
	} else if err != nil {
		return nil, err
	}

	ttl, err := r.db.TTL(ctx, value).Result()
	if err != nil {
		return nil, err
	}

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return nil, err
	}

	token := &models.RefreshToken{
		Value:     value,
		ExpiresAt: time.Now().Add(ttl),
		UserID:    userUUID,
	}

	return token, nil

}

func (r *RedisRepository) Delete(ctx context.Context, value string) error {
	return r.db.Del(ctx, value).Err()
}

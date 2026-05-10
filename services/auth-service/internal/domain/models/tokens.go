package models

import (
	"time"

	"github.com/google/uuid"
)

type AccessToken struct {
	Value     string
	ExpiresAt time.Time
	UserID    uuid.UUID
}

type RefreshToken struct {
	Value     string
	ExpiresAt time.Time
	UserID    uuid.UUID
}

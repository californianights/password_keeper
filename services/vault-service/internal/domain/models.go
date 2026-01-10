package domain

import (
	"errors"
	"time"
)

type VaultItem struct {
	ID        uint       `json:"id"`
	OwnerID   uint       `json:"owner_id"`
	Name      string     `json:"name"`
	Username  string     `json:"username"`
	Service   string     `json:"service"`
	Tags      []string   `json:"tags"`
	Secret    string     `json:"secret"`
	ExpiresAt *time.Time `json:"expires_at"`
	CreatedAt time.Time  `json:"created_at"`
}

type VaultItemVersion struct {
	ID        uint      `json:"id"`
	ItemID    uint      `json:"item_id"`
	Version   int       `json:"version"`
	Secret    string    `json:"secret"`
	CreatedAt time.Time `json:"created_at"`
}

var ErrExpired = errors.New("expired")

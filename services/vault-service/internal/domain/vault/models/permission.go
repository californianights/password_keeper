package models

import (
	"time"
)

type Permission string

const (
	PermissionReadMetadata Permission = "read_metadata"
	PermissionReveal       Permission = "reveal"
	PermissionUpdateMeta   Permission = "update_metadata"
	PermissionRotate       Permission = "rotate_payload"
	PermissionDelete       Permission = "delete"
	PermissionGrantAccess  Permission = "grant_access"
)

type AccessGrant struct {
	ID          string
	SecretID    SecretID
	Subject     SubjectRef
	Permissions []Permission
	OneTime     bool
	ExpiresAt   *time.Time
	ConsumedAt  *time.Time
	CreatedBy   string
	CreatedAt   time.Time
	RevokedAt   *time.Time
}

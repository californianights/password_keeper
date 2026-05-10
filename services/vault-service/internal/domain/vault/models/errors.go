package models

import "errors"

var (
	ErrSecretExpired   = errors.New("secret expired")
	ErrSecretArchived  = errors.New("secret archived")
	ErrRevealForbidden = errors.New("reveal forbidden")
)

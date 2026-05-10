package models

import "time"

type SecretID string

type SecretKind string

const (
	SecretKindOpaque             SecretKind = "opaque"
	SecretKindCredential         SecretKind = "credential"
	SecretKindSecureNote         SecretKind = "secure_note"
	SecretKindDocument           SecretKind = "document"
	SecretKindFile               SecretKind = "file"
	SecretKindCertificate        SecretKind = "certificate"
	SecretKindExternalCapability SecretKind = "external_capability"
)

type SecretStatus string

const (
	SecretStatusActive   SecretStatus = "active"
	SecretStatusArchived SecretStatus = "archived"
	SecretStatusDeleted  SecretStatus = "deleted"
)

type Secret struct {
	ID             SecretID
	Scope          OwnershipScope
	Metadata       SecretMetadata
	Status         SecretStatus
	CurrentVersion int
	CreatedBy      string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	ArchivedAt     *time.Time
	DeletedAt      *time.Time
}

type SecretVersion struct {
	SecretID     SecretID
	Version      int
	Payload      ProtectedPayload
	Encryption   EncryptionInfo
	CreatedBy    string
	CreatedAt    time.Time
	SupersededAt *time.Time
}

type SecretMetadata struct {
	Title       string
	Description string
	Kind        SecretKind
	Tags        []string
	Labels      map[string]string
	ExpiresAt   *time.Time
}

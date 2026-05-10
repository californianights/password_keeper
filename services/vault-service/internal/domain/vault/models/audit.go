package models

import "time"

type AuditEventType string

const (
	AuditEventSecretCreated   AuditEventType = "secret_created"
	AuditEventMetadataUpdated AuditEventType = "metadata_updated"
	AuditEventVersionCreated  AuditEventType = "version_created"
	AuditEventSecretRevealed  AuditEventType = "secret_revealed"
	AuditEventAccessGranted   AuditEventType = "access_granted"
	AuditEventAccessRevoked   AuditEventType = "access_revoked"
	AuditEventSecretArchived  AuditEventType = "secret_archived"
	AuditEventSecretDeleted   AuditEventType = "secret_deleted"
)

type AuditEvent struct {
	ID         string
	SecretID   SecretID
	Actor      SubjectRef
	Type       AuditEventType
	OccurredAt time.Time
	Metadata   map[string]string
}

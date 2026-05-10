package models

type ScopeKind string

const (
	ScopeKindPersonal ScopeKind = "personal"
	ScopeKindTeam     ScopeKind = "team"
)

type OwnershipScope struct {
	Kind ScopeKind
	ID   string
}

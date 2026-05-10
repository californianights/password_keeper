package models

type SubjectKind string

const (
	SubjectKindUser           SubjectKind = "user"
	SubjectKindTeam           SubjectKind = "team"
	SubjectKindServiceAccount SubjectKind = "service_account"
	SubjectKindInviteLink     SubjectKind = "invite_link"
)

type SubjectRef struct {
	Kind SubjectKind
	ID   string
}

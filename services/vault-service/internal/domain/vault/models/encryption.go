package models

type EncryptionInfo struct {
	KeyID     string
	Algorithm string
	Nonce     string
	Digest    string
}

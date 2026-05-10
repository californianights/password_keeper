package models

type PayloadFormat string

const (
	PayloadFormatText              PayloadFormat = "text"
	PayloadFormatStructured        PayloadFormat = "structured"
	PayloadFormatBinary            PayloadFormat = "binary"
	PayloadFormatCapability        PayloadFormat = "capability"
	PayloadFormatExternalReference PayloadFormat = "external_reference"
)

type PayloadSchema struct {
	Name    string
	Version string
}

type ProtectedPayload struct {
	Format     PayloadFormat
	Schema     PayloadSchema
	MediaType  string
	SizeBytes  int64
	Ciphertext []byte
	Digest     string
}

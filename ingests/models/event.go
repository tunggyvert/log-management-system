package models

type IngestEvent struct {
	TenantID string
	Source   string
	Payload  []byte
}

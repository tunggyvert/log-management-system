package models

import (
	"time"
)

type Log struct {
	Timestamp  time.Time              `json:"@timestamp"`
	TenantID   string                 `json:"tenant_id"`
	Source     string                 `json:"source"`
	EventType  string                 `json:"event_type"`
	Severity   string                 `json:"severity"`
	Action     string                 `json:"action"`
	Attributes map[string]interface{} `json:"attributes"`
	Tags       []string               `json:"_tags"`
	RawLog     string                 `json:"raw_log"`
}

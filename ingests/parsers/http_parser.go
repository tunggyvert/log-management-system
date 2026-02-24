package parsers

import (
	"encoding/json"
	"fmt"
	"ingests/models"
	"time"
)

type HTTPAPIParser struct{}

func NewHTTPAPIParser() LogParser {
	return &HTTPAPIParser{}
}

type httpRawLog struct {
	Tenant    string `json:"tenant"`
	Source    string `json:"source"`
	EventType string `json:"event_type"`
	User      string `json:"user"`
	IP        string `json:"ip"`
	Reason    string `json:"reason"`
	Timestamp string `json:"@timestamp"`
}

func (p *HTTPAPIParser) Parse(rawPayload []byte) (*models.NormalizedLog, error) {
	var raw httpRawLog

	if err := json.Unmarshal(rawPayload, &raw); err != nil {
		return nil, fmt.Errorf("failed to parse HTTP API JSON: %v", err)
	}

	parsedTime, err := time.Parse(time.RFC3339, raw.Timestamp)
	if err != nil {
		parsedTime, err = time.Parse("2006-01-02T15:04:05Z", raw.Timestamp)
		if err != nil {
			parsedTime = time.Now()
		}
	}
	normalized := &models.NormalizedLog{
		Timestamp: parsedTime,
		Tenant:    raw.Tenant,
		Source:    raw.Source,
		EventType: raw.EventType,
		User:      raw.User,
		SourceIP:  raw.IP,
		Raw:       string(rawPayload),
	}

	normalized.Severity = 2
	normalized.Action = "success"

	// ถ้ามี Reason สมมติว่าเกิดการผิดพลาด (เช่น "Invalid Password")
	if raw.Reason != "" {
		normalized.Severity = 6
		normalized.Action = "error"
	}

	// Destructive / High-impact events
	// ใช้ raw.EventType เพราะไม่มี raw.EventName
	switch raw.EventType {
	case "DeleteUser", "DeleteConfig", "DropDatabase":
		if normalized.Severity < 7 {
			normalized.Severity = 7
			normalized.Action = "alert"
		}
	}

	return normalized, nil
}

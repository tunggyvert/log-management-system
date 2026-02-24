package parsers

import (
	"encoding/json"
	"fmt"
	"time"

	"ingests/models"
)

// m365RawLog represents the expected JSON format from Microsoft 365
// Sample: {"CreationTime":"2024-01-10T10:00:00","Operation":"UserLoginFailed","UserId":"user@company.com","ClientIP":"1.2.3.4"}
type m365RawLog struct {
	CreationTime string `json:"CreationTime"`
	Operation    string `json:"Operation"`
	UserId       string `json:"UserId"`
	ClientIP     string `json:"ClientIP"`
}

type M365Parser struct{}

func NewM365Parser() LogParser {
	return &M365Parser{}
}

func (p *M365Parser) Parse(rawPayload []byte) (*models.NormalizedLog, error) {
	var raw m365RawLog

	if err := json.Unmarshal(rawPayload, &raw); err != nil {
		return nil, fmt.Errorf("m365: failed to parse JSON payload: %w", err)
	}

	var parsedTime time.Time
	if raw.CreationTime != "" {
		// M365 sample doesn't specify timezone (e.g., "2024-01-10T10:00:00")
		// Assume UTC for standard audit logs
		t, err := time.Parse("2006-01-02T15:04:05", raw.CreationTime)
		if err == nil {
			parsedTime = t
		}
	}
	if parsedTime.IsZero() {
		parsedTime = time.Now()
	}

	normalized := &models.NormalizedLog{
		Timestamp:    parsedTime,
		Source:       "microsoft365",
		Vendor:       "Microsoft",
		Product:      "M365 Audit",
		EventType:    raw.Operation,
		SourceIP:     raw.ClientIP,
		User:         raw.UserId,
		CloudService: "Microsoft 365",
		Raw:          string(rawPayload),
	}

	//Severity & Action Mapping
	normalized.Severity = 2
	normalized.Action = "success"

	switch raw.Operation {
	case "UserLoginFailed":
		normalized.Severity = 8
		normalized.Action = "failure"
	case "AddUserToRole", "UpdateRole":
		normalized.Severity = 5
		normalized.Action = "alert" // Monitor privilege escalation
	case "FileDownloaded", "FileUploaded":
		normalized.Severity = 1
		normalized.Action = "success" // Routine audit
	}

	return normalized, nil
}

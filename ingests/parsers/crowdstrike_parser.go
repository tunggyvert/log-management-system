package parsers

import (
	"encoding/json"
	"fmt"
	"time"

	"ingests/models"
)

// csRawLog represents the expected JSON format from CrowdStrike Falcon
// Sample (simplified): {"timestamp":"2024-01-10T10:00:00Z","DetectName":"Malware","SeverityName":"High","ComputerName":"PC-01","UserName":"john.doe"}
type csRawLog struct {
	Timestamp    string `json:"timestamp"`
	DetectName   string `json:"DetectName"`
	SeverityName string `json:"SeverityName"` // e.g. "Low", "Medium", "High", "Critical"
	ComputerName string `json:"ComputerName"`
	UserName     string `json:"UserName"`
}

type CrowdStrikeParser struct{}

func NewCrowdStrikeParser() LogParser {
	return &CrowdStrikeParser{}
}

func (p *CrowdStrikeParser) Parse(rawPayload []byte) (*models.NormalizedLog, error) {
	var raw csRawLog

	if err := json.Unmarshal(rawPayload, &raw); err != nil {
		return nil, fmt.Errorf("crowdstrike: failed to parse JSON payload: %w", err)
	}

	var parsedTime time.Time
	if raw.Timestamp != "" {
		t, err := time.Parse(time.RFC3339, raw.Timestamp)
		if err == nil {
			parsedTime = t
		}
	}
	if parsedTime.IsZero() {
		parsedTime = time.Now()
	}

	normalized := &models.NormalizedLog{
		Timestamp: parsedTime,
		Source:    "crowdstrike",
		Vendor:    "CrowdStrike",
		Product:   "Falcon Endpoint Protection",
		EventType: raw.DetectName,
		User:      raw.UserName,
		Raw:       string(rawPayload),
	}

	// 3. Severity & Action Mapping from CrowdStrike SeverityName
	normalized.Action = "detect" // Primary action for EDR is detection

	switch raw.SeverityName {
	case "Informational", "Low":
		normalized.Severity = 2
	case "Medium":
		normalized.Severity = 5
	case "High":
		normalized.Severity = 8
		normalized.Action = "block" // Often high severity are blocked automatically
	case "Critical":
		normalized.Severity = 10
		normalized.Action = "block"
	default:
		normalized.Severity = 0 // Unknown
	}

	return normalized, nil
}

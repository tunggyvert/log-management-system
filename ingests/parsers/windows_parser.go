package parsers

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"ingests/models"
)

// WindowsParser parses Windows Event Logs in Key=Value format.
// Sample: EventID=4625 Hostname=WIN-SRV01 User=administrator SrcIP=10.0.0.5 Status=0xC000006D SubStatus=0xC0000064
type WindowsParser struct{}

func NewWindowsParser() LogParser {
	return &WindowsParser{}
}

func (p *WindowsParser) Parse(rawPayload []byte) (*models.NormalizedLog, error) {
	payload := string(rawPayload)
	tokens := strings.Fields(payload) // Split by whitespace

	normalized := &models.NormalizedLog{
		Timestamp: time.Now(), // Windows events in this format often lack time, use ingest time
		Source:    "windows_event_log",
		Vendor:    "Microsoft",
		Product:   "Windows",
		Raw:       payload,
	}

	var eventID int
	var status string
	var subStatus string

	// Zero-allocation loop (mostly) for iterating key-value pairs
	for _, token := range tokens {
		parts := strings.SplitN(token, "=", 2)
		if len(parts) != 2 {
			continue // Skip malformed tokens
		}

		key := parts[0]
		val := parts[1]

		switch key {
		case "EventID":
			if id, err := strconv.Atoi(val); err == nil {
				eventID = id
				normalized.EventType = fmt.Sprintf("EventID %d", id)
			}
		case "Hostname":
			// Host field is not standardized in NormalizedLog, we can skip or map to attributes
			_ = val
		case "User":
			normalized.User = val
		case "SrcIP":
			normalized.SourceIP = val
		case "Status":
			status = val
		case "SubStatus":
			subStatus = val
		}
	}

	// Severity & Action Mapping based on EventID
	switch eventID {
	case 4624: // Successful Logon
		normalized.Severity = 2
		normalized.Action = "success"
		normalized.EventType = "Logon Success"
	case 4625: // Failed Logon
		normalized.Severity = 8
		normalized.Action = "failure"
		normalized.EventType = "Logon Failed"

		// Add reason mapping if status is provided
		if status == "0xC000006D" && subStatus == "0xC0000064" {
			normalized.EventType = "Logon Failed (User doesn't exist)"
		} else if status == "0xC000006D" && subStatus == "0xC000006A" {
			normalized.EventType = "Logon Failed (Wrong Password)"
		}

	case 4634, 4647: // Logoff
		normalized.Severity = 1
		normalized.Action = "logoff"
	case 4720: // User Created
		normalized.Severity = 5
		normalized.Action = "audit"
		normalized.EventType = "User Created"
	case 4726: // User Deleted
		normalized.Severity = 7
		normalized.Action = "alert"
		normalized.EventType = "User Deleted"
	case 1102: // Audit log cleared!
		normalized.Severity = 10 // Critical Security Event
		normalized.Action = "alert"
		normalized.EventType = "Audit Log Cleared"
	default:
		// Unknown event ID
		normalized.Severity = 3
		normalized.Action = "unknown"
	}

	return normalized, nil
}

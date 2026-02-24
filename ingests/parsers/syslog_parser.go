package parsers

import (
	"strconv"
	"strings"
	"time"

	"ingests/models"
)

// SyslogParser parses RFC3164 syslog messages.
// Sample: <14>Jan 10 10:00:00 fw01 kernel: ACCEPT IN=eth0 OUT=eth1 SRC=192.168.1.10 DST=8.8.8.8
type SyslogParser struct{}

func NewSyslogParser() LogParser {
	return &SyslogParser{}
}

func (p *SyslogParser) Parse(rawPayload []byte) (*models.NormalizedLog, error) {

	payload := string(rawPayload)
	normalized := &models.NormalizedLog{
		Source:  "syslog",
		Vendor:  "Generic",
		Product: "Syslog Endpoint",
		Raw:     payload,
	}

	// Parse <PRIVAL> part
	// Find the end of <PRI>
	closeBracket := strings.Index(payload, ">")
	if closeBracket > 0 && closeBracket < 5 { // <0> to <191>
		priStr := payload[1:closeBracket]
		pri, err := strconv.Atoi(priStr)
		if err == nil {
			// RFC3164 Facility & Severity decoding
			// facility := pri / 8
			severity := pri % 8

			// Syslog Severity Mapping (0 Emergency - 7 Debug)
			// Map to our 0-10 scale
			switch severity {
			case 0, 1: // Emerg, Alert
				normalized.Severity = 10
				normalized.Action = "alert"
			case 2, 3: // Crit, Err
				normalized.Severity = 8
				normalized.Action = "error"
			case 4: // Warning
				normalized.Severity = 5
				normalized.Action = "warning"
			case 5: // Notice
				normalized.Severity = 3
				normalized.Action = "notice"
			case 6, 7: // Info, Debug
				normalized.Severity = 1
				normalized.Action = "info"
			}
		}
		// Move payload pointer forward
		payload = payload[closeBracket+1:]
	} else {
		normalized.Severity = 2
		normalized.Action = "unknown"
	}

	// Parse Date (Mmm dd hh:mm:ss) vs Hostname
	// RFC3164 timestamp is EXACTLY 15 characters
	if len(payload) > 16 {
		timeStr := payload[:15]
		t, err := time.Parse("Jan _2 15:04:05", timeStr)
		if err == nil {

			now := time.Now()
			normalized.Timestamp = time.Date(
				now.Year(), t.Month(), t.Day(),
				t.Hour(), t.Minute(), t.Second(), 0, time.Local,
			)
		} else {
			normalized.Timestamp = time.Now()
		}

		payload = strings.TrimSpace(payload[15:])
	} else {
		normalized.Timestamp = time.Now()
	}

	//Parse Hostname and Process
	//เช่น "fw01 kernel: ACCEPT IN=..."
	parts := strings.SplitN(payload, ": ", 2)
	header := parts[0]
	message := ""
	if len(parts) == 2 {
		message = parts[1]
	} else {
		message = parts[0]
	}

	// Extract hostname / process from header
	headerParts := strings.SplitN(header, " ", 2)
	if len(headerParts) > 0 {
		_ = headerParts[0]
		if len(headerParts) > 1 {
			normalized.Product = headerParts[1] // เช่น "kernel" or "sshd[123]"
		}
	}

	// Parse body KV pairs if available  (firewall logs)
	if message != "" {
		normalized.EventType = "syslog_message"

		tokens := strings.Fields(message)
		for _, token := range tokens {
			if kv := strings.SplitN(token, "=", 2); len(kv) == 2 {
				key := kv[0]
				val := kv[1]

				switch key {
				case "SRC":
					normalized.SourceIP = val
				case "DST":
					_ = val
				case "USER":
					normalized.User = val
				}
			} else {
				// If first token isn't KV, it might be the action/state (e.g., "ACCEPT")
				if normalized.Action == "unknown" || normalized.Action == "info" {
					if token == "ACCEPT" || token == "DROP" || token == "REJECT" {
						normalized.Action = strings.ToLower(token)
					}
				}
			}
		}
	}

	return normalized, nil
}

package models

import "time"

type NormalizedLog struct {
	Timestamp    time.Time `json:"@timestamp"`
	Tenant       string    `json:"tenant"`
	Source       string    `json:"source"`
	Vendor       string    `json:"vendor,omitempty"`
	Product      string    `json:"product,omitempty"`
	EventType    string    `json:"event_type,omitempty"`
	EventSubtype string    `json:"event_subtype,omitempty"`
	Severity     int       `json:"severity"`
	Action       string    `json:"action,omitempty"`
	SourceIP     string    `json:"src_ip,omitempty"`
	User         string    `json:"user,omitempty"`
	CloudAccount string    `json:"cloud.account_id,omitempty"`
	CloudRegion  string    `json:"cloud_region,omitempty"`
	CloudService string    `json:"cloud_service,omitempty"`
	Raw          string    `json:"raw"`
}

package models

import "time"

type Alert struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	AlertName string    `json:"alert_name"`
	Severity  string    `json:"severity"`
	Message   string    `json:"message"`
	IsRead    bool      `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}

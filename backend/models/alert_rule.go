package models

import "time"

// AlertRule represents a notification channel configuration for a tenant.
// Channel can be "email" or "line".
//   - email: {"to": "admin@company.com", "smtp_host": "smtp.gmail.com", "smtp_port": 587, "smtp_user": "...", "smtp_pass": "..."}
//   - line:  {"token": "LINE_NOTIFY_TOKEN"}
type AlertRule struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Channel   string    `json:"channel"`
	Config    string    `json:"config"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}

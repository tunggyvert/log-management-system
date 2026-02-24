package models

import "time"

// SearchLogRequest ใช้รับค่า Query String จาก URL (?source=aws&page=1)
type SearchLogRequest struct {
	TenantID  string     `json:"-"`
	Keyword   string     `query:"keyword"`
	Source    string     `query:"source"`
	EventType string     `query:"event_type"`
	Severity  *int       `query:"severity"`   // ใช้ Pointer (*) เพื่อแยกระหว่างค่า 0 กับไม่มีการส่งค่ามา
	StartTime *time.Time `query:"start_time"` // เวลาเริ่มต้น (RFC3339)
	EndTime   *time.Time `query:"end_time"`   // เวลาสิ้นสุด (RFC3339)
	Page      int        `query:"page" validate:"min=1"`
	Limit     int        `query:"limit" validate:"min=1,max=100"`
}

type PaginatedLogResponse struct {
	Data       []Log `json:"data"`
	Total      int   `json:"total"`
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalPages int   `json:"total_pages"`
}

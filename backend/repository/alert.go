package repository

import (
	"database/sql"
	"log-backend/models"
)

type AlertRepository interface {
	CreateAlert(tenantID, alertName string, severity int, message string) error
	GetAlerts(tenantID string) ([]models.Alert, error)
	MarkAsRead(alertID, tenantID string) error
	CountRecentByType(tenantID, eventType string, withinMinutes int) (int, error)
}

type alertRepository struct {
	db *sql.DB
}

func NewAlertRepository(db *sql.DB) AlertRepository {
	return &alertRepository{db: db}
}

func (r *alertRepository) CreateAlert(tenantID, alertName string, severity int, message string) error {
	query := `INSERT INTO alerts (tenant_id, alert_name, severity, message) VALUES ($1, $2, $3, $4)`
	_, err := r.db.Exec(query, tenantID, alertName, severity, message)
	if err != nil {
		return err
	}
	return nil
}

func (r *alertRepository) GetAlerts(tenantID string) ([]models.Alert, error) {
	query := `SELECT id, tenant_id, alert_name, severity, message, is_read, created_at 
	           FROM alerts WHERE tenant_id = $1 ORDER BY created_at DESC LIMIT 100`
	rows, err := r.db.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []models.Alert
	for rows.Next() {
		var a models.Alert
		if err := rows.Scan(&a.ID, &a.TenantID, &a.AlertName, &a.Severity, &a.Message, &a.IsRead, &a.CreatedAt); err != nil {
			return nil, err
		}
		alerts = append(alerts, a)
	}
	return alerts, nil
}

func (r *alertRepository) MarkAsRead(alertID, tenantID string) error {
	query := `UPDATE alerts SET is_read = true WHERE id = $1 AND tenant_id = $2`
	_, err := r.db.Exec(query, alertID, tenantID)
	return err
}

// CountRecentByType นับจำนวน log ที่ตรงเงื่อนไข event_type ภายในช่วงเวลาที่กำหนด
// ใช้สำหรับ Rule Engine เช่น "Login Failed >= 5 ครั้งใน 1 นาที"
func (r *alertRepository) CountRecentByType(tenantID, eventType string, withinMinutes int) (int, error) {
	query := `SELECT COUNT(*) FROM logs 
	           WHERE tenant_id = $1 
	             AND event_type = $2 
	             AND timestamp > NOW() - ($3::int * INTERVAL '1 minute')`
	var count int
	err := r.db.QueryRow(query, tenantID, eventType, withinMinutes).Scan(&count)
	return count, err
}

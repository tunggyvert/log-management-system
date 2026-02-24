package repository

import (
	"database/sql"
	"log-backend/models"
)

type AlertRuleRepository interface {
	GetActiveRules(tenantID string) ([]models.AlertRule, error)
	CreateRule(tenantID, channel, config string) error
	GetAllRules(tenantID string) ([]models.AlertRule, error)
}

type alertRuleRepository struct {
	db *sql.DB
}

func NewAlertRuleRepository(db *sql.DB) AlertRuleRepository {
	return &alertRuleRepository{db: db}
}

func (r *alertRuleRepository) GetActiveRules(tenantID string) ([]models.AlertRule, error) {
	query := `SELECT id, tenant_id, channel, config, is_active, created_at
	           FROM alert_rules WHERE tenant_id = $1 AND is_active = true`
	rows, err := r.db.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rules []models.AlertRule
	for rows.Next() {
		var r models.AlertRule
		if err := rows.Scan(&r.ID, &r.TenantID, &r.Channel, &r.Config, &r.IsActive, &r.CreatedAt); err != nil {
			return nil, err
		}
		rules = append(rules, r)
	}
	return rules, nil
}

func (r *alertRuleRepository) CreateRule(tenantID, channel, config string) error {
	query := `INSERT INTO alert_rules (tenant_id, channel, config) VALUES ($1, $2, $3::jsonb)`
	_, err := r.db.Exec(query, tenantID, channel, config)
	return err
}

func (r *alertRuleRepository) GetAllRules(tenantID string) ([]models.AlertRule, error) {
	query := `SELECT id, tenant_id, channel, config, is_active, created_at
	           FROM alert_rules WHERE tenant_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rules []models.AlertRule
	for rows.Next() {
		var r models.AlertRule
		if err := rows.Scan(&r.ID, &r.TenantID, &r.Channel, &r.Config, &r.IsActive, &r.CreatedAt); err != nil {
			return nil, err
		}
		rules = append(rules, r)
	}
	return rules, nil
}

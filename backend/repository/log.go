package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"log-backend/models"
	"strings"

	"github.com/lib/pq"
)

type LogRepository interface {
	GetTopField(ctx context.Context, tenantID string, field string, limit int) ([]models.TopChart, error)
	GetTimeline(ctx context.Context, tenantID string, interval string) ([]models.TimelineChart, error)
	SearchLogs(ctx context.Context, req models.SearchLogRequest) ([]models.Log, int, error)
}

type logRepository struct {
	db *sql.DB
}

func NewLogRepository(db *sql.DB) LogRepository {
	return &logRepository{db: db}
}

func (r *logRepository) GetTopField(ctx context.Context, tenantID string, field string, limit int) ([]models.TopChart, error) {
	// Sprintf ใช้เฉพาะกับชื่อ column (ไม่ใช่ user input จึงปลอดภัย)
	query := fmt.Sprintf(`
		SELECT attributes->>'%s' as label, COUNT(*) as value
		FROM logs
		WHERE tenant_id = $1 AND attributes->>'%s' IS NOT NULL
		GROUP BY label
		ORDER BY value DESC
		LIMIT $2`, field, field)

	rows, err := r.db.QueryContext(ctx, query, tenantID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.TopChart
	for rows.Next() {
		var item models.TopChart
		if err := rows.Scan(&item.Label, &item.Value); err != nil {
			return nil, err
		}
		results = append(results, item)
	}
	return results, nil
}

func (r *logRepository) GetTimeline(ctx context.Context, tenantID string, interval string) ([]models.TimelineChart, error) {
	query := `
		SELECT date_trunc($2, timestamp) as time_bucket, COUNT(*)
		FROM logs
		WHERE tenant_id = $1
		GROUP BY time_bucket
		ORDER BY time_bucket ASC`

	rows, err := r.db.QueryContext(ctx, query, tenantID, interval)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.TimelineChart
	for rows.Next() {
		var item models.TimelineChart
		if err := rows.Scan(&item.Time, &item.Count); err != nil {
			return nil, err
		}
		results = append(results, item)
	}
	return results, nil
}

func (r *logRepository) SearchLogs(ctx context.Context, req models.SearchLogRequest) ([]models.Log, int, error) {
	// Base query + conditions
	conditions := []string{"tenant_id = $1"}
	args := []interface{}{req.TenantID}
	argID := 2

	// fix: เปลี่ยนจาก != " " (space) เป็น != "" และแก้ Source ให้ใช้ column "source" แทน "event_type"
	if req.Source != "" {
		conditions = append(conditions, fmt.Sprintf("source = $%d", argID))
		args = append(args, req.Source)
		argID++
	}
	if req.EventType != "" {
		conditions = append(conditions, fmt.Sprintf("event_type = $%d", argID))
		args = append(args, req.EventType)
		argID++
	}
	if req.Severity != nil {
		conditions = append(conditions, fmt.Sprintf("severity = $%d", argID))
		args = append(args, *req.Severity)
		argID++
	}
	if req.StartTime != nil && req.EndTime != nil {
		conditions = append(conditions, fmt.Sprintf("timestamp BETWEEN $%d AND $%d", argID, argID+1))
		args = append(args, *req.StartTime, *req.EndTime)
		argID += 2
	}
	if req.Keyword != "" {
		// ค้นหาแบบ ILIKE (case-insensitive) ใน raw_log หรือ attributes
		conditions = append(conditions, fmt.Sprintf("(raw_log ILIKE $%d OR attributes::text ILIKE $%d)", argID, argID))
		args = append(args, "%"+req.Keyword+"%")
		argID++
	}

	whereClause := strings.Join(conditions, " AND ")

	// Count total rows for pagination
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM logs WHERE %s`, whereClause)
	var total int
	if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Query actual data with pagination
	offset := (req.Page - 1) * req.Limit
	dataQuery := fmt.Sprintf(`
		SELECT timestamp, tenant_id, source, event_type,
		severity, action, attributes, _tags, raw_log
		FROM logs
		WHERE %s
		ORDER BY timestamp DESC
		LIMIT $%d OFFSET $%d`, whereClause, argID, argID+1)
	args = append(args, req.Limit, offset)

	rows, err := r.db.QueryContext(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var logs []models.Log
	for rows.Next() {
		var l models.Log

		var action sql.NullString  // รองรับกรณี action เป็น NULL
		var rawLog sql.NullString  // รองรับกรณี raw_log เป็น NULL
		var attributesBytes []byte // รองรับ JSONB (Go จะมองเห็นเป็น Byte Slice)
		var tags pq.StringArray    // ใช้ pq.StringArray เพื่อรับ TEXT[] จาก PostgreSQL

		err := rows.Scan(
			&l.Timestamp,
			&l.TenantID,
			&l.Source,
			&l.EventType,
			&l.Severity,
			&action,
			&attributesBytes,
			&tags,
			&rawLog,
		)
		if err != nil {
			return nil, 0, err
		}

		if action.Valid {
			l.Action = action.String
		}
		if rawLog.Valid {
			l.RawLog = rawLog.String
		}

		// แปลง pq.StringArray → []string ปกติ
		l.Tags = []string(tags)
		if l.Tags == nil {
			l.Tags = []string{} // ป้องกัน null ส่งกลับไปยัง Frontend
		}

		// แปลง JSONB (Byte Slice) → map[string]interface{}
		l.Attributes = make(map[string]interface{})
		if len(attributesBytes) > 0 {
			if err := json.Unmarshal(attributesBytes, &l.Attributes); err != nil {
				log.Printf("Warning: failed to unmarshal attributes for log at %s: %v\n", l.Timestamp, err)
			}
		}

		logs = append(logs, l)
	}

	return logs, total, nil
}

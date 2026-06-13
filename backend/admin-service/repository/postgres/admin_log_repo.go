package postgres

import (
	"context"
	"database/sql"
	"time"

	"github.com/voice-diary/backend/admin-service/domain"
)

type AdminLogRepository struct {
	db *sql.DB
}

func NewAdminLogRepository(db *sql.DB) *AdminLogRepository {
	return &AdminLogRepository{db: db}
}

func (r *AdminLogRepository) Create(ctx context.Context, log *domain.AdminLog) error {
	callCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	_, err := r.db.ExecContext(callCtx, `
		INSERT INTO admin_logs (admin_user_id, action, target_type, target_id, details, ip_address, created_at)
		VALUES ($1, $2, $3, $4, $5, NULLIF($6, '')::inet, NOW())
	`, log.AdminUserID, log.Action, log.TargetType, log.TargetID, log.Details, log.IPAddress)
	return err
}

func (r *AdminLogRepository) List(ctx context.Context, limit, offset int) ([]domain.AdminLog, error) {
	callCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	rows, err := r.db.QueryContext(callCtx, `
		SELECT id, admin_user_id, action, COALESCE(target_type, ''), COALESCE(target_id, ''), COALESCE(details, '{}'::jsonb), COALESCE(ip_address::text, ''), created_at
		FROM admin_logs
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	logs := make([]domain.AdminLog, 0, limit)
	for rows.Next() {
		var l domain.AdminLog
		if err := rows.Scan(&l.ID, &l.AdminUserID, &l.Action, &l.TargetType, &l.TargetID, &l.Details, &l.IPAddress, &l.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, nil
}

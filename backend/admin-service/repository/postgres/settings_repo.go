package postgres

import (
	"context"
	"database/sql"
	"time"

	"github.com/voice-diary/backend/admin-service/domain"
)

type SettingsRepository struct {
	db *sql.DB
}

func NewSettingsRepository(db *sql.DB) *SettingsRepository {
	return &SettingsRepository{db: db}
}

func (r *SettingsRepository) GetAll(ctx context.Context) ([]domain.Setting, error) {
	callCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	rows, err := r.db.QueryContext(callCtx, `
		SELECT key, value, COALESCE(description, ''), updated_at
		FROM app_settings
		ORDER BY key
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	settings := make([]domain.Setting, 0, 8)
	for rows.Next() {
		var item domain.Setting
		if err := rows.Scan(&item.Key, &item.Value, &item.Description, &item.UpdatedAt); err != nil {
			return nil, err
		}
		settings = append(settings, item)
	}
	return settings, nil
}

func (r *SettingsRepository) UpsertMany(ctx context.Context, settings []domain.Setting) error {
	callCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	tx, err := r.db.BeginTx(callCtx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, s := range settings {
		if _, err := tx.ExecContext(callCtx, `
			INSERT INTO app_settings (key, value, description, updated_at)
			VALUES ($1, $2, $3, NOW())
			ON CONFLICT (key) DO UPDATE
			SET value = EXCLUDED.value,
			    description = EXCLUDED.description,
			    updated_at = NOW()
		`, s.Key, s.Value, s.Description); err != nil {
			return err
		}
	}
	return tx.Commit()
}

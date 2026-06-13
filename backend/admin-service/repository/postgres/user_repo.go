package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/voice-diary/backend/admin-service/domain"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) List(ctx context.Context, page, limit int, search string) ([]domain.User, int32, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	offset := (page - 1) * limit

	callCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	searchExpr := "%" + search + "%"
	var total int32
	if err := r.db.QueryRowContext(callCtx, `
		SELECT COUNT(1)
		FROM users
		WHERE ($1 = '' OR email ILIKE $2 OR username ILIKE $2)
	`, search, searchExpr).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count users failed: %w", err)
	}

	rows, err := r.db.QueryContext(callCtx, `
		SELECT id, email, username, is_admin, blocked_at, block_reason, created_at
		FROM users
		WHERE ($1 = '' OR email ILIKE $2 OR username ILIKE $2)
		ORDER BY created_at DESC
		LIMIT $3 OFFSET $4
	`, search, searchExpr, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list users failed: %w", err)
	}
	defer rows.Close()

	users := make([]domain.User, 0, limit)
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.ID, &u.Email, &u.Username, &u.IsAdmin, &u.BlockedAt, &u.BlockReason, &u.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("scan user failed: %w", err)
		}
		users = append(users, u)
	}
	return users, total, nil
}

func (r *UserRepository) GetByID(ctx context.Context, userID string) (*domain.User, error) {
	callCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	var u domain.User
	err := r.db.QueryRowContext(callCtx, `
		SELECT id, email, username, is_admin, blocked_at, block_reason, created_at
		FROM users
		WHERE id = $1
	`, userID).Scan(&u.ID, &u.Email, &u.Username, &u.IsAdmin, &u.BlockedAt, &u.BlockReason, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) Block(ctx context.Context, userID, reason string) error {
	callCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	_, err := r.db.ExecContext(callCtx, `
		UPDATE users
		SET blocked_at = NOW(), block_reason = $1, updated_at = NOW()
		WHERE id = $2
	`, reason, userID)
	return err
}

func (r *UserRepository) Unblock(ctx context.Context, userID string) error {
	callCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	_, err := r.db.ExecContext(callCtx, `
		UPDATE users
		SET blocked_at = NULL, block_reason = NULL, updated_at = NOW()
		WHERE id = $1
	`, userID)
	return err
}

func (r *UserRepository) Delete(ctx context.Context, userID string) error {
	callCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	_, err := r.db.ExecContext(callCtx, `DELETE FROM users WHERE id = $1`, userID)
	return err
}

func (r *UserRepository) CountStats(ctx context.Context) (total, today, week int32, err error) {
	callCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	err = r.db.QueryRowContext(callCtx, `SELECT COUNT(1) FROM users`).Scan(&total)
	if err != nil {
		return
	}
	err = r.db.QueryRowContext(callCtx, `SELECT COUNT(1) FROM users WHERE created_at >= CURRENT_DATE`).Scan(&today)
	if err != nil {
		return
	}
	err = r.db.QueryRowContext(callCtx, `SELECT COUNT(1) FROM users WHERE created_at >= NOW() - INTERVAL '7 days'`).Scan(&week)
	return
}

func (r *UserRepository) RegistrationsByDay(ctx context.Context, days int) ([]domain.DayCount, error) {
	callCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	rows, err := r.db.QueryContext(callCtx, `
		SELECT to_char(day::date, 'YYYY-MM-DD') AS day,
		       COALESCE(cnt, 0)::int
		FROM generate_series(CURRENT_DATE - ($1::int - 1), CURRENT_DATE, '1 day') AS day
		LEFT JOIN (
			SELECT DATE(created_at) AS d, COUNT(1) AS cnt
			FROM users
			WHERE created_at >= CURRENT_DATE - ($1::int - 1)
			GROUP BY DATE(created_at)
		) s ON s.d = day::date
		ORDER BY day
	`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]domain.DayCount, 0, days)
	for rows.Next() {
		var item domain.DayCount
		if err := rows.Scan(&item.Day, &item.Count); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, nil
}

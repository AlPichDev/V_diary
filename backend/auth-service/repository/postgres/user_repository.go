package postgres

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/voice-diary/backend/auth-service/domain"
)

type userRepository struct {
	db *sql.DB
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *sql.DB) domain.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(user *domain.User) error {
	user.ID = uuid.New().String()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	query := `
		INSERT INTO users (id, email, password_hash, username, tier, trial_used, trial_activated_at, trial_ends_at, is_admin, blocked_at, block_reason, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`

	_, err := r.db.Exec(
		query,
		user.ID,
		user.Email,
		user.PasswordHash,
		user.Username,
		user.GetEffectiveTier(),
		user.TrialUsed,
		user.TrialActivatedAt,
		user.TrialEndsAt,
		user.IsAdmin,
		user.BlockedAt,
		user.BlockReason,
		user.CreatedAt,
		user.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

func (r *userRepository) GetByID(id string) (*domain.User, error) {
	query := `
		SELECT id, email, password_hash, username, tier, trial_used, trial_activated_at, trial_ends_at, is_admin, blocked_at, block_reason, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	user := &domain.User{}
	err := r.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Username,
		&user.Tier,
		&user.TrialUsed,
		&user.TrialActivatedAt,
		&user.TrialEndsAt,
		&user.IsAdmin,
		&user.BlockedAt,
		&user.BlockReason,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

func (r *userRepository) GetByEmail(email string) (*domain.User, error) {
	query := `
		SELECT id, email, password_hash, username, tier, trial_used, trial_activated_at, trial_ends_at, is_admin, blocked_at, block_reason, created_at, updated_at
		FROM users
		WHERE email = $1
	`

	user := &domain.User{}
	err := r.db.QueryRow(query, email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Username,
		&user.Tier,
		&user.TrialUsed,
		&user.TrialActivatedAt,
		&user.TrialEndsAt,
		&user.IsAdmin,
		&user.BlockedAt,
		&user.BlockReason,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

func (r *userRepository) Update(user *domain.User) error {
	user.UpdatedAt = time.Now()

	query := `
		UPDATE users
		SET email = $1, password_hash = $2, username = $3, tier = $4, trial_used = $5, trial_activated_at = $6, trial_ends_at = $7, is_admin = $8, blocked_at = $9, block_reason = $10, updated_at = $11
		WHERE id = $12
	`

	_, err := r.db.Exec(
		query,
		user.Email,
		user.PasswordHash,
		user.Username,
		user.Tier,
		user.TrialUsed,
		user.TrialActivatedAt,
		user.TrialEndsAt,
		user.IsAdmin,
		user.BlockedAt,
		user.BlockReason,
		user.UpdatedAt,
		user.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

func (r *userRepository) Delete(id string) error {
	query := `DELETE FROM users WHERE id = $1`

	_, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}

func (r *userRepository) CheckAdmin(id string) (bool, error) {
	query := `SELECT is_admin FROM users WHERE id = $1`
	var isAdmin bool
	if err := r.db.QueryRow(query, id).Scan(&isAdmin); err != nil {
		if err == sql.ErrNoRows {
			return false, fmt.Errorf("user not found")
		}
		return false, fmt.Errorf("failed to check admin flag: %w", err)
	}
	return isAdmin, nil
}

func (r *userRepository) CheckBlocked(id string) (bool, string, error) {
	query := `SELECT blocked_at, COALESCE(block_reason, '') FROM users WHERE id = $1`
	var blockedAt sql.NullTime
	var reason string
	if err := r.db.QueryRow(query, id).Scan(&blockedAt, &reason); err != nil {
		if err == sql.ErrNoRows {
			return false, "", fmt.Errorf("user not found")
		}
		return false, "", fmt.Errorf("failed to check blocked flag: %w", err)
	}
	return blockedAt.Valid, reason, nil
}

func (r *userRepository) ActivateTrial(id string, now time.Time) (*domain.User, error) {
	trialEndsAt := now.UTC().Add(7 * 24 * time.Hour)
	query := `
		UPDATE users
		SET
			tier = 'premium',
			trial_used = TRUE,
			trial_activated_at = $2,
			trial_ends_at = $3,
			updated_at = $2
		WHERE id = $1
		  AND trial_used = FALSE
		  AND (trial_ends_at IS NULL OR trial_ends_at <= $2)
		RETURNING id, email, password_hash, username, tier, trial_used, trial_activated_at, trial_ends_at, is_admin, blocked_at, block_reason, created_at, updated_at
	`

	user := &domain.User{}
	err := r.db.QueryRow(query, id, now.UTC(), trialEndsAt).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Username,
		&user.Tier,
		&user.TrialUsed,
		&user.TrialActivatedAt,
		&user.TrialEndsAt,
		&user.IsAdmin,
		&user.BlockedAt,
		&user.BlockReason,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("trial already used or active")
		}
		return nil, fmt.Errorf("failed to activate trial: %w", err)
	}

	return user, nil
}

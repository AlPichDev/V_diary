package domain

import (
	"time"
)

const (
	TierBasic     = "basic"
	TierPremium   = "premium"
	TierUnlimited = "unlimited"
)

// User represents a user entity
type User struct {
	ID               string
	Email            string
	PasswordHash     string
	Username         string
	Tier             string
	TrialUsed        bool
	TrialActivatedAt *time.Time
	TrialEndsAt      *time.Time
	IsAdmin          bool
	BlockedAt        *time.Time
	BlockReason      *string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (u *User) IsPremiumTrialActive() bool {
	if u == nil || u.TrialEndsAt == nil {
		return false
	}
	return time.Now().UTC().Before(u.TrialEndsAt.UTC())
}

func (u *User) GetEffectiveTier() string {
	if u == nil {
		return TierBasic
	}
	if u.IsAdmin {
		return TierUnlimited
	}
	if u.IsPremiumTrialActive() {
		return TierPremium
	}
	if u.Tier == "" {
		return TierBasic
	}
	return u.Tier
}

// UserRepository defines the interface for user data operations
type UserRepository interface {
	Create(user *User) error
	GetByID(id string) (*User, error)
	GetByEmail(email string) (*User, error)
	Update(user *User) error
	Delete(id string) error
	CheckAdmin(id string) (bool, error)
	CheckBlocked(id string) (bool, string, error)
	ActivateTrial(id string, now time.Time) (*User, error)
}

// Session represents a user session
type Session struct {
	UserID       string
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
	CreatedAt    time.Time
}

// SessionRepository defines the interface for session operations
type SessionRepository interface {
	Create(session *Session) error
	GetByAccessToken(token string) (*Session, error)
	GetByRefreshToken(token string) (*Session, error)
	Delete(accessToken string) error
	DeleteByUserID(userID string) error
}

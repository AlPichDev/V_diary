package domain

import "time"

type User struct {
	ID          string
	Email       string
	Username    string
	IsAdmin     bool
	BlockedAt   *time.Time
	BlockReason *string
	CreatedAt   time.Time
}

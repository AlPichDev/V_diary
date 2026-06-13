package domain

import (
	"encoding/json"
	"time"
)

type AdminLog struct {
	ID          int64
	AdminUserID string
	Action      string
	TargetType  string
	TargetID    string
	Details     json.RawMessage
	IPAddress   string
	CreatedAt   time.Time
}

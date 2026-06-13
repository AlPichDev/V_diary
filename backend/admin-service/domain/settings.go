package domain

import "time"

type Setting struct {
	Key         string
	Value       string
	Description string
	UpdatedAt   time.Time
}

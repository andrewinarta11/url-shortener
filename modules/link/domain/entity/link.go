package entity

import "time"

type Link struct {
	Code           string
	LongURL        string
	CreatedAt      time.Time
	ExpiresAt      time.Time
	ClickCount     int64
	LastAccessedAt *time.Time
}

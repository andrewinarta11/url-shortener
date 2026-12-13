package domain

import "errors"

var (
	ErrNotFound          = errors.New("link not found")
	ErrCodeAlreadyExists = errors.New("link code already exists")
	ErrLinkExpired       = errors.New("link has expired")
	ErrStorage           = errors.New("storage operation failed")
	ErrInvalidLink       = errors.New("invalid link")
	ErrInvalidURL        = errors.New("invalid URL")
	ErrInvalidTTL        = errors.New("invalid TTL")
	ErrCodeGeneration    = errors.New("failed to generate short code")
)

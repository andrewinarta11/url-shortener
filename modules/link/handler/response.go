package handler

import (
	"time"

	"url-shortener/modules/link/domain/entity"
)

type CreateLinkResponse struct {
	Code      string    `json:"code"`
	ShortURL  string    `json:"short_url"`
	LongURL   string    `json:"long_url"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

type LinkStatsResponse struct {
	Code           string     `json:"code"`
	LongURL        string     `json:"long_url"`
	CreatedAt      time.Time  `json:"created_at"`
	ExpiresAt      time.Time  `json:"expires_at"`
	ClickCount     int64      `json:"clickCount"`
	LastAccessedAt *time.Time `json:"last_accessed_at,omitempty"`
}

func toCreateLinkResponse(
	link *entity.Link,
	baseURL string,
) CreateLinkResponse {
	return CreateLinkResponse{
		Code:      link.Code,
		ShortURL:  baseURL + "/s/" + link.Code,
		LongURL:   link.LongURL,
		CreatedAt: link.CreatedAt,
		ExpiresAt: link.ExpiresAt,
	}
}

func toLinkStatsResponse(link *entity.Link) LinkStatsResponse {
	return LinkStatsResponse{
		Code:           link.Code,
		LongURL:        link.LongURL,
		CreatedAt:      link.CreatedAt,
		ExpiresAt:      link.ExpiresAt,
		ClickCount:     link.ClickCount,
		LastAccessedAt: link.LastAccessedAt,
	}
}

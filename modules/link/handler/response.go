package handler

import (
	"time"

	"url-shortener/modules/link/domain/entity"
)

type CreateLinkResponse struct {
	Code      string    `json:"code"`
	ShortURL  string    `json:"shortUrl"`
	LongURL   string    `json:"longUrl"`
	CreatedAt time.Time `json:"createdAt"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type LinkStatsResponse struct {
	Code           string     `json:"code"`
	LongURL        string     `json:"longUrl"`
	CreatedAt      time.Time  `json:"createdAt"`
	ExpiresAt      time.Time  `json:"expiresAt"`
	ClickCount     int64      `json:"clickCount"`
	LastAccessedAt *time.Time `json:"lastAccessedAt,omitempty"`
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

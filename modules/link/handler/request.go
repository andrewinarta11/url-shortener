package handler

type CreateLinkRequest struct {
	LongURL    string `json:"long_url"`
	TTLSeconds *int64 `json:"ttlSeconds,omitempty"`
}

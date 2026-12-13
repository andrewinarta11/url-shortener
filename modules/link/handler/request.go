package handler

type CreateLinkRequest struct {
	LongURL    string `json:"longUrl"`
	TTLSeconds *int64 `json:"ttlSeconds,omitempty"`
}

package shorturl

import "sync"

type ShortenRequest struct {
	URL string `json:"url"`
}

// url map
type ShortenResponse struct {
	ShortCode string
	ShortURL  string
	LongURL   string
}

type Store struct {
	mu       sync.RWMutex
	mappings map[string]string // short code -> long url
}

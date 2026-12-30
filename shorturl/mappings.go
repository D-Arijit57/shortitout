package shorturl

import (
	"errors"
	"sync"
)

type ShortenRequest struct {
	URL string `json:"url"`
}

// ShortenResponse is the body returned after a short URL is created.
type ShortenResponse struct {
	ShortCode string `json:"short_code"`
	ShortURL  string `json:"short_url"`
	LongURL   string `json:"original_url"`
}

// sentinel errors
var (
	ErrAlreadyExists = errors.New("url already exists")
	ErrMaxAttempts   = errors.New("max attempts completed")
)

// store is where the mappings live (storage)
// it lives as long as the server runs
type Store struct {
	mu sync.RWMutex // net/http handles connections in separate go routines, so two requests can use your map at the same time
	// that's the reason why we need a mutex
	mappings map[string]string // short code -> long url
}

// if you write to a map that was never initialized
// it needs to be created first
func NewStore() *Store {
	return &Store{
		mappings: make(map[string]string),
	}
}

func (s *Store) Save(code, longURL string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, exists := s.mappings[code]
	// if the url already exists do not overwrite
	// as we have to return early as if the url exists in the map
	if exists {
		return ErrAlreadyExists
	}
	// only one go routine at a time
	// gets to modify the critical section
	s.mappings[code] = longURL
	return nil
}
func (s *Store) Get(code string) (string, bool) {
	// a read lock is needed even for reads,
	// as another goroutine might be writing at the same moment
	s.mu.RLock()
	defer s.mu.RUnlock()
	longURL, ok := s.mappings[code]
	return longURL, ok
}

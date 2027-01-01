package shorturl

import (
	"errors"
	"sync"
	"time"
)

// map stores {longURL, createdAt}
// Entry is what the store keeps for each short code.
type Entry struct {
	LongURL   string    `json:"original_url"`
	CreatedAt time.Time // time it was created
}
type ShortenRequest struct {
	URL string `json:"url"`
}

// ShortenResponse is the body returned after a short URL is created.
type ShortenResponse struct {
	ShortCode string `json:"short_code"`
	ShortURL  string `json:"short_url"`
	LongURL   string `json:"original_url"`
}

// InfoResponse is the body returned for a short link's details.
type InfoResponse struct {
	ShortCode string    `json:"short_code"`
	LongURL   string    `json:"original_url"`
	CreatedAt time.Time `json:"created_at"`
}

// sentinel errors
var (
	ErrAlreadyExists = errors.New("code is already taken")
	ErrMaxAttempts   = errors.New("max attempts completed")
)

// store is where the mappings live (storage)
// it lives as long as the server runs
type Store struct {
	mu sync.RWMutex // net/http handles connections in separate go routines, so two requests can use your map at the same time
	// that's the reason why we need a mutex
	mappings map[string]Entry // short code -> {long url, createdAt}
}

// if you write to a map that was never initialized
// it needs to be created first
func NewStore() *Store {
	return &Store{
		mappings: make(map[string]Entry),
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
	s.mappings[code] = Entry{LongURL: longURL, CreatedAt: time.Now()}
	return nil
}
func (s *Store) Get(code string) (Entry, bool) {
	// a read lock is needed even for reads,
	// as another goroutine might be writing at the same moment
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.mappings[code]
	return entry, ok
}

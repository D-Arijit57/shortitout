package shorturl

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"net/url"
)

const allowedChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// validate the url
func validate(rawURL string) error {
	// url should be non empty
	if rawURL == "" {
		return errors.New("url is required")
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid url format: %w", err)
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return errors.New("url must start with http:// or https://")
	}
	// ensures the URL actually contains a domain name or IP address
	if parsed.Host == "" {
		return errors.New("url must include a valid host")
	}

	return nil
}

// generating the random code for the url
func generateCode() (string, error) {

	// total length of the string
	const length = 7

	// result string
	res := make([]byte, length)

	allowedCharsLen := big.NewInt(int64(len(allowedChars)))

	for i := range res {
		num, err := rand.Int(rand.Reader, allowedCharsLen)
		if err != nil {
			return "", err
		}
		res[i] = allowedChars[num.Int64()]
	}
	return string(res), nil
}

// Handler holds what the HTTP handlers need between requests.
type Handler struct {
	store   *Store
	baseURL string // prefix of every short URL, without a trailing slash
}

func NewHandler(store *Store, baseURL string) *Handler {
	return &Handler{store: store, baseURL: baseURL}
}

// retry mechanism
func retryOnError(maxAttempts int, retryable error, fn func() error) error {
	var err error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		err = fn()
		// if there is no error
		if err == nil {
			return nil
		}
		// Abort immediately if the error is NOT the specific one we want to retry
		if !errors.Is(err, retryable) {
			return err
		}
	}
	// return the result as well as the cause
	return fmt.Errorf("%w, because:  %w", ErrMaxAttempts, err)
}

// shorten handler (main)
func (h *Handler) ShortenHandler(w http.ResponseWriter, r *http.Request) {
	var req ShortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	longURL := req.URL
	if err := validate(longURL); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	const maxAttempts = 5
	var code string
	// Retry mechanism invoker (it's scope covers generateCode(), Save())
	err := retryOnError(maxAttempts, ErrAlreadyExists, func() error {
		c, err := generateCode()
		// check for any unexpected error in generateCode()
		if err != nil {
			return err
		}
		// check for any error during Saving
		if err := h.store.Save(c, longURL); err != nil {
			return err
		}
		code = c
		return nil
	})
	if err != nil {
		log.Printf("create short code: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// headers must be set before WriteHeader
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	resp := ShortenResponse{
		ShortCode: code,
		ShortURL:  h.baseURL + "/" + code,
		LongURL:   longURL,
	}
	// the status is already sent, so an encoding error can only be logged
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("encode response: %v", err)
	}
}

// redirection
func (h *Handler) RedirectHandler(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	// if the code is empty
	if code == "" {
		http.Error(w, "missing code", http.StatusBadRequest)
		return
	}

	entry, ok := h.store.Get(code)
	// check for unknown code , if the mapped long code empty
	// its an unknown code
	if !ok {
		http.Error(w, "unknown code", http.StatusNotFound)
		return
	}

	// redirect
	http.Redirect(w, r, entry.LongURL, http.StatusFound)

}

func (h *Handler) InfoHandler(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if code == "" {
		http.Error(w, "missing code", http.StatusBadRequest)
		return
	}

	entry, ok := h.store.Get(code)
	if !ok {
		http.Error(w, "unknown code", http.StatusNotFound)
		return
	}
	// initialize the object
	resp := InfoResponse{
		ShortCode: code,
		LongURL:   entry.LongURL,
		CreatedAt: entry.CreatedAt,
	}
	// set the header first
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// encode
	if err := json.NewEncoder(w).Encode(&resp); err != nil {
		log.Printf("encode response: %v", err)
	}

}

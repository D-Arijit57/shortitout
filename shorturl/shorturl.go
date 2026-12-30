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
	const allowedChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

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

	code, err := generateCode()
	if err != nil {
		log.Printf("generate code: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// TODO: retry with a new code on ErrAlreadyExists
	if err := h.store.Save(code, longURL); err != nil {
		log.Printf("save code %q: %v", code, err)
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

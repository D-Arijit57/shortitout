package shorturl

import (
	"encoding/json"
	"errors"
	"fmt"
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

func ShortenHandler(w http.ResponseWriter, r *http.Request) {
	var req ShortenRequest
	err := json.NewDecoder(r.Body).Decode(&req)

	// check if the request body is valid or not
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// assign the url
	url := req.URL

	// validation
	if err := validate(url); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// shorten the url
}

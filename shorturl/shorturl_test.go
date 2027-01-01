package shorturl

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{name: "http", url: "http://go.dev"},
		{name: "https with path and query", url: "https://go.dev/doc?x=1"},
		{name: "empty", url: "", wantErr: true},
		{name: "no scheme", url: "go.dev", wantErr: true},
		{name: "wrong scheme", url: "ftp://go.dev", wantErr: true},
		{name: "no host", url: "https://", wantErr: true},
		{name: "malformed", url: "http://[::1", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validate(tt.url)
			if (err != nil) != tt.wantErr {
				t.Errorf("validate(%q) error = %v, wantErr %t", tt.url, err, tt.wantErr)
			}
		})
	}
}

func TestGenerateCode(t *testing.T) {
	const allowed = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	// the output is random, so check its properties many times
	for range 1000 {
		code, err := generateCode()
		if err != nil {
			t.Fatalf("generateCode: %v", err)
		}
		if len(code) != 7 {
			t.Fatalf("len(%q) = %d, want 7", code, len(code))
		}
		for _, c := range code {
			if !strings.ContainsRune(allowed, c) {
				t.Fatalf("code %q has disallowed character %q", code, c)
			}
		}
	}
}

func TestShortenHandler(t *testing.T) {
	store := NewStore()
	h := NewHandler(store, "http://localhost:8080")

	req := httptest.NewRequest(http.MethodPost, "/api/urls", strings.NewReader(`{"url":"https://go.dev"}`))
	rec := httptest.NewRecorder()
	h.ShortenHandler(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}

	var resp ShortenResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if want := "http://localhost:8080/" + resp.ShortCode; resp.ShortURL != want {
		t.Errorf("short_url = %q, want %q", resp.ShortURL, want)
	}
	if resp.LongURL != "https://go.dev" {
		t.Errorf("original_url = %q, want %q", resp.LongURL, "https://go.dev")
	}
	if got, ok := store.Get(resp.ShortCode); !ok || got.LongURL != "https://go.dev" {
		t.Errorf("stored = (%q, %t), want (\"https://go.dev\", true)", got, ok)
	}
}

func TestShortenHandlerBadRequest(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "not json", body: "hello"},
		{name: "empty body", body: ""},
		{name: "invalid url", body: `{"url":"go.dev"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewHandler(NewStore(), "http://localhost:8080")
			req := httptest.NewRequest(http.MethodPost, "/api/urls", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()
			h.ShortenHandler(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestRetryOnError(t *testing.T) {
	// arrange
	calls := 0

	// act
	err := retryOnError(5, ErrAlreadyExists, func() error {
		calls++
		return ErrAlreadyExists // pretend every code is taken
	})
	// assert
	if !errors.Is(err, ErrMaxAttempts) {
		t.Errorf("Got %v but wanted %v", err, ErrMaxAttempts)
	}
	// this test checks if we have got the reason why all the attempts failed
	if !errors.Is(err, ErrAlreadyExists) {
		t.Errorf("Got %v but wanted %v", err, ErrAlreadyExists)
	}
	if calls != 5 {
		t.Errorf("calls = %d, want 5", calls)
	}

}

func TestRedirectHandler(t *testing.T) {
	store := NewStore()
	if err := store.Save("abc1234", "https://go.dev"); err != nil {
		t.Fatalf("Save: %v", err)
	}
	h := NewHandler(store, "http://localhost:8080")

	// the mux fills in r.PathValue("code"), so requests must go through it
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{code}", h.RedirectHandler)

	tests := []struct {
		name         string
		path         string
		wantStatus   int
		wantLocation string
	}{
		{name: "known code", path: "/abc1234", wantStatus: http.StatusFound, wantLocation: "https://go.dev"},
		{name: "unknown code", path: "/nope123", wantStatus: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if got := rec.Header().Get("Location"); got != tt.wantLocation {
				t.Errorf("Location = %q, want %q", got, tt.wantLocation)
			}
		})
	}
}

func TestInfoHandler(t *testing.T) {
	store := NewStore()
	if err := store.Save("abc1234", "https://go.dev"); err != nil {
		t.Fatalf("Save: %v", err)
	}
	h := NewHandler(store, "http://localhost:8080")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/urls/{code}", h.InfoHandler)

	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantCode   string
		wantURL    string
	}{
		{name: "known code", path: "/api/urls/abc1234", wantStatus: http.StatusOK, wantCode: "abc1234", wantURL: "https://go.dev"},
		{name: "unknown code", path: "/api/urls/nope123", wantStatus: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			// an error response has no JSON body to check
			if tt.wantStatus != http.StatusOK {
				return
			}
			// check the header
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
			// check the response
			// 1.shortcode, 2. longurl, 3. createdat(shouldn't be zero)
			var resp InfoResponse
			if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if resp.ShortCode != tt.wantCode {
				t.Errorf("short_code = %q, want %q", resp.ShortCode, tt.wantCode)
			}
			if resp.LongURL != tt.wantURL {
				t.Errorf("original_url = %q, want %q", resp.LongURL, tt.wantURL)
			}
			if resp.CreatedAt.IsZero() {
				t.Error("created_at is zero")
			}
		})
	}
}

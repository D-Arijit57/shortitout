// Package health reports whether the server is running.
package health

import (
	"io"
	"log"
	"net/http"
)

// Handler replies 200 with a small JSON body.
func Handler(w http.ResponseWriter, r *http.Request) {
	// headers must be set before WriteHeader
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// the status is already sent, so a write error can only be logged
	if _, err := io.WriteString(w, `{"message":"resource is alive"}`); err != nil {
		log.Printf("write health response: %v", err)
	}
}

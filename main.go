package main

import (
	"log"
	"net/http"
	"shortitout/health"
	"shortitout/shorturl"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", health.HealthHandler)
	mux.HandleFunc("POST /api/urls", shorturl.ShortenHandler)
	// turn on the server
	log.Println("Server listening")

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}

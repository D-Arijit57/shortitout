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
	// one store and handler for the whole life of the server
	h := shorturl.NewHandler(shorturl.NewStore(), "http://localhost:8080")
	mux.HandleFunc("POST /api/urls", h.ShortenHandler)
	mux.HandleFunc("GET /{code}", h.RedirectHandler)
	// turn on the server
	log.Println("Server listening")

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}

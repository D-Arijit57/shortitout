package main

import (
	"log"
	"net/http"
	"shortitout/health"
	"shortitout/shorturl"
)

func main() {
	mux := http.NewServeMux()
	// check health
	mux.HandleFunc("GET /health", health.Handler)
	// one store and handler for the whole life of the server
	h := shorturl.NewHandler(shorturl.NewStore(), "http://localhost:8080")
	// short the url
	mux.HandleFunc("POST /api/urls", h.ShortenHandler)
	// redirect to the main page through the short url
	mux.HandleFunc("GET /{code}", h.RedirectHandler)
	// information about a short link
	mux.HandleFunc("GET /api/urls/{code}", h.InfoHandler)
	// turn on the server
	log.Println("Server listening")

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}

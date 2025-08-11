package main

import (
	"log"
	"net/http"
	"urlshortener/internal/datastore"
	"urlshortener/internal/handlers"
	"urlshortener/internal/service"
)

func main() {
	store := datastore.NewMemoryStore()
	svc := service.NewURLService(store)
	h := handlers.NewHandler(svc)

	http.HandleFunc("/shorten", h.CreateShortURL)
	http.HandleFunc("/", h.Redirect)

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

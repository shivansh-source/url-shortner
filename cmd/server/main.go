package main

import (
	"log"
	"net/http"

	"github.com/shivansh/url-shortner/internal/datastore"

	"github.com/shivansh/url-shortner/internal/handlers"
	"github.com/shivansh/url-shortner/internal/service"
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

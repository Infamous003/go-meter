package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func getRoutes(l *log.Logger) http.Handler {
	r := chi.NewRouter()

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		l.Println("Root endpoint accessed")
		w.Write([]byte("What's up"))
	})

	return r
}

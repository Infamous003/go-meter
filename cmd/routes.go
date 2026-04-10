package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func getRoutes(l *log.Logger) http.Handler {
	r := chi.NewRouter()

	r.Get("/", rootHandler(l))

	return r
}

func rootHandler(l *log.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l.Printf("Root endpoint accessed")
		msg := envelope{
			"message": "Welcome to go-meter - A multi-tenant usage metering system",
		}

		if err := writeJSON(w, msg, http.StatusOK); err != nil {
			writeError(w, http.StatusOK, msg)
			return
		}
	}
}

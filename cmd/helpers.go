package main

import (
	"encoding/json"
	"net/http"
)

type envelope map[string]any

func writeError(w http.ResponseWriter, status int, message any) {
	w.WriteHeader(status)
	e := envelope{
		"error": message,
	}
	json.NewEncoder(w).Encode(e)
}

func writeJSON(w http.ResponseWriter, data envelope, status int) error {
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(data)
}

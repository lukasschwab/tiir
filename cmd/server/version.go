package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/lukasschwab/tiir/internal/buildversion"
)

func getVersion(w http.ResponseWriter, r *http.Request) {
	// ServeMux also matches HEAD to a GET pattern; this endpoint is GET-only.
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	info, ok := buildversion.Read()
	if !ok {
		http.Error(w, "build information unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(info); err != nil {
		log.Printf("error encoding version: %v", err)
	}
}

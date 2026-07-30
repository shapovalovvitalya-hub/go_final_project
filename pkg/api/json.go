package api

import (
	"encoding/json"
	"log"
	"net/http"
)

// writeJSON is a helper function that writes the provided data as JSON to the
// HTTP response with the given status code.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("writeJSON: encode response: %v", err)
	}
}
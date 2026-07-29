package api

import (
	"encoding/json"
	"net/http"
)

// writeJSON is a helper function that writes the provided data as JSON to the HTTP response.
func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	json.NewEncoder(w).Encode(data)
}

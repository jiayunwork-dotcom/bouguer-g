package server

import (
	"encoding/json"
	"net/http"
)

// errorResponse is the JSON body returned for any failed request. The web
// console reads the "error" field and shows it to the user, so the message is
// written for a human rather than for an internal log.
type errorResponse struct {
	Error string `json:"error"`
}

// writeError writes a JSON error body with the given HTTP status code.
func writeError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(errorResponse{Error: msg})
}

// writeJSON writes a successful JSON response with the given status code.
func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

package httpserver

import (
	"encoding/json"
	"net/http"
)

// Envelope is the standard API response wrapper:
// { success, code, message?, data, meta? }.
type Envelope struct {
	Success bool   `json:"success"`
	Code    int    `json:"code"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data"`
	Meta    any    `json:"meta,omitempty"`
}

// Paginated is the standard pagination metadata.
type Paginated struct {
	Total      int `json:"total"`
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	TotalPages int `json:"total_pages"`
}

// WriteJSON writes an envelope with the given HTTP status.
func WriteJSON(w http.ResponseWriter, status int, data any, meta any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Envelope{
		Success: status >= 200 && status < 300,
		Code:    status,
		Data:    data,
		Meta:    meta,
	})
}

// WriteError writes an error envelope. AppError carries the HTTP status;
// fallback is 500.
func WriteError(w http.ResponseWriter, err error) {
	status := StatusOf(err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Envelope{
		Success: false,
		Code:    status,
		Message: messageOf(err),
		Data:    nil,
	})
}

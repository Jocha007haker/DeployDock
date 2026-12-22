package response

import (
	"encoding/json"
	"net/http"
)

type ErrorPayload struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

func JSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload != nil {
		_ = json.NewEncoder(w).Encode(payload)
	}
}

func Error(w http.ResponseWriter, status int, err string, message ...string) {
	msg := ""
	if len(message) > 0 {
		msg = message[0]
	}
	JSON(w, status, ErrorPayload{
		Error:   err,
		Message: msg,
	})
}

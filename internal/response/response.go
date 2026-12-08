// Package response writes the shared JSON envelopes for HTTP handlers.
package response

import (
	"encoding/json"
	"log"
	"net/http"
)

type successBody struct {
	Data any `json:"data"`
}

// Success writes a JSON response containing data.
func Success(w http.ResponseWriter, status int, data any) {
	body, err := json.Marshal(successBody{Data: data})
	if err != nil {
		log.Printf("encode HTTP response: %v", err)
		Error(w, http.StatusInternalServerError, CodeInternalError, http.StatusText(http.StatusInternalServerError))
		return
	}
	writeJSON(w, status, body)
}

func writeJSON(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		log.Printf("write HTTP response: %v", err)
	}
}

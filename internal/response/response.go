// Package response writes the shared JSON envelopes for HTTP handlers.
package response

import (
	"encoding/json"
	"log"
	"net/http"
)

type ErrorCode string

const (
	CodeInvalidJSON      ErrorCode = "INVALID_JSON"
	CodeValidationError  ErrorCode = "VALIDATION_ERROR"
	CodeUnauthorized     ErrorCode = "UNAUTHORIZED"
	CodeConflict         ErrorCode = "CONFLICT"
	CodeNotFound         ErrorCode = "NOT_FOUND"
	CodeMethodNotAllowed ErrorCode = "METHOD_NOT_ALLOWED"
	CodeInternalError    ErrorCode = "INTERNAL_ERROR"
)

type successBody struct {
	Data any `json:"data"`
}

type errorBody struct {
	Error errorDetails `json:"error"`
}

type errorDetails struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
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

// Error writes a JSON response containing a stable code and a client-facing message.
func Error(w http.ResponseWriter, status int, code ErrorCode, message string) {
	body, _ := json.Marshal(errorBody{Error: errorDetails{Code: code, Message: message}})
	writeJSON(w, status, body)
}

func writeJSON(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		log.Printf("write HTTP response: %v", err)
	}
}

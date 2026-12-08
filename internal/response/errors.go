package response

import (
	"encoding/json"
	"errors"
	"net/http"
)

var (
	ErrBucketNameUnavailable = errors.New("bucket name unavailable")
	ErrBucketNotFound        = errors.New("bucket not found")
	ErrBucketOwnerNotFound   = errors.New("bucket owner not found")
	ErrInvalidCredentials    = errors.New("invalid credentials")
	ErrInvalidJWTSecret      = errors.New("JWT_SECRET must be at least 32 bytes")
	ErrUsernameUnavailable   = errors.New("username unavailable")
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

type errorBody struct {
	Error errorDetails `json:"error"`
}

type errorDetails struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
}

// Error writes a JSON response containing a stable code and a client-facing message.
func Error(w http.ResponseWriter, status int, code ErrorCode, message string) {
	body, _ := json.Marshal(errorBody{Error: errorDetails{Code: code, Message: message}})
	writeJSON(w, status, body)
}

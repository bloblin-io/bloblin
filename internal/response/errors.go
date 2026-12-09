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
	ErrBucketPageOutOfRange  = errors.New("bucket page out of range")
	ErrInvalidBucketSort     = errors.New("invalid bucket sort")
	ErrInvalidCredentials    = errors.New("invalid credentials")
	ErrInvalidJWTSecret      = errors.New("JWT_SECRET must be at least 32 bytes")
	ErrInvalidRefreshToken   = errors.New("invalid refresh token")
	ErrSessionRevoked        = errors.New("session revoked")
	ErrWrongCurrentPassword  = errors.New("incorrect current password")
	ErrUsernameUnavailable   = errors.New("username unavailable")
)

type ErrorCode string

const (
	CodeInvalidJSON      ErrorCode = "INVALID_JSON"
	CodeValidationError  ErrorCode = "VALIDATION_ERROR"
	CodeUnauthorized     ErrorCode = "UNAUTHORIZED"
	CodeForbidden        ErrorCode = "FORBIDDEN"
	CodeConflict         ErrorCode = "CONFLICT"
	CodeNotFound         ErrorCode = "NOT_FOUND"
	CodeMethodNotAllowed ErrorCode = "METHOD_NOT_ALLOWED"
	CodeInternalError    ErrorCode = "INTERNAL_ERROR"
)

const (
	MessageSignInRequired        = "Sign in to continue."
	MessageInvalidCredentials    = "The username or password is incorrect."
	MessageInvalidLoginDetails   = "Check your sign-in details and try again."
	MessageInvalidSignupDetails  = "Check your account details and try again."
	MessageInvalidRefreshToken   = "The refresh token is invalid or expired. Sign in again."
	MessageCrossOriginAuth       = "Send authentication requests from the same origin."
	MessageInvalidResetDetails   = "Check your password details and try again."
	MessageWrongCurrentPassword  = "The current password is incorrect."
	MessageUsernameUnavailable   = "That username is already in use."
	MessageInvalidBucketDetails  = "Check the bucket details and try again."
	MessageInvalidBucketID       = "Choose a valid bucket and try again."
	MessageInvalidBucketQuery    = "Check the bucket list options and try again."
	MessageInvalidBucketSort     = "Choose id, name, or createdAt, with an optional :asc or :desc."
	MessageBucketNotFound        = "Bucket not found."
	MessageBucketOwnerNotFound   = "Sign in again to continue."
	MessageBucketNameUnavailable = "That bucket name is already in use."
	MessageBucketPageOutOfRange  = "Page number is too large."
	MessageRouteNotFound         = "This address could not be found."
	MessageMethodNotAllowed      = "This action is unavailable here."
	MessageInternalError         = "Something went wrong. Try again later."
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

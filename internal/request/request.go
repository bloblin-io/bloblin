// Package request parses inputs shared by HTTP handlers.
package request

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"object-storage/internal/response"
)

// ReadJSON decodes a single non-null JSON value into a DTO.
// On failure it writes a bad request response and returns nil.
func ReadJSON[T any](w http.ResponseWriter, r *http.Request, invalidMessage string) *T {
	var body *T
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&body); err != nil || body == nil {
		response.Error(w, http.StatusBadRequest, response.CodeInvalidJSON, invalidMessage)
		return nil
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		response.Error(w, http.StatusBadRequest, response.CodeInvalidJSON, "Request body must contain a single JSON object")
		return nil
	}
	return body
}

// ReadID reads a positive path parameter that fits in a signed 64-bit integer.
// On failure it writes a bad request response and returns false.
func ReadID(w http.ResponseWriter, r *http.Request, param, invalidMessage string) (uint64, bool) {
	id, err := strconv.ParseUint(r.PathValue(param), 10, 63)
	if err != nil || id == 0 {
		response.Error(w, http.StatusBadRequest, response.CodeValidationError, invalidMessage)
		return 0, false
	}
	return id, true
}

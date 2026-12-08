// Package request parses inputs shared by HTTP handlers.
package request

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"

	"github.com/bloblin-io/bloblin/internal/response"

	"github.com/gorilla/schema"
)

var queryDecoder = func() *schema.Decoder {
	decoder := schema.NewDecoder()
	decoder.SetAliasTag("json")
	decoder.ZeroEmpty(true)
	return decoder
}()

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

// ReadQuery decodes URL query parameters into a struct using its json tags.
// On failure it writes a bad request response and returns nil.
func ReadQuery[T any](w http.ResponseWriter, r *http.Request, invalidMessage string) *T {
	values, err := url.ParseQuery(r.URL.RawQuery)
	var query T
	if err != nil || queryDecoder.Decode(&query, values) != nil {
		response.Error(w, http.StatusBadRequest, response.CodeValidationError, invalidMessage)
		return nil
	}
	return &query
}

func ReadID(w http.ResponseWriter, r *http.Request, param, invalidMessage string) (uint64, bool) {
	id, err := strconv.ParseUint(r.PathValue(param), 10, 63)
	if err != nil || id == 0 {
		response.Error(w, http.StatusBadRequest, response.CodeValidationError, invalidMessage)
		return 0, false
	}
	return id, true
}

// Package response writes the shared JSON envelopes for HTTP handlers.
package response

import (
	"encoding/json"
	"log"
	"net/http"
)

type successBody struct {
	Data any             `json:"data"`
	Meta *PaginationMeta `json:"meta,omitempty"`
}

// PaginationMeta describes a page and the size of the filtered collection.
type PaginationMeta struct {
	Page            int   `json:"page"`
	PageSize        int   `json:"pageSize"`
	TotalPages      int64 `json:"totalPages"`
	Total           int64 `json:"total"`
	HasNextPage     bool  `json:"hasNextPage"`
	HasPreviousPage bool  `json:"hasPreviousPage"`
}

// Success writes a JSON response containing data.
func Success(w http.ResponseWriter, status int, data any) {
	writeSuccess(w, status, successBody{Data: data})
}

// Paginated writes a page of data and its metadata.
func Paginated(w http.ResponseWriter, data any, meta PaginationMeta) {
	writeSuccess(w, http.StatusOK, successBody{Data: data, Meta: &meta})
}

func writeSuccess(w http.ResponseWriter, status int, payload successBody) {
	body, err := json.Marshal(payload)
	if err != nil {
		log.Printf("encode HTTP response: %v", err)
		Error(w, http.StatusInternalServerError, CodeInternalError, MessageInternalError)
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

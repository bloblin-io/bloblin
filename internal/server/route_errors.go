package server

import (
	"net/http"

	"github.com/bloblin-io/bloblin/internal/response"
)

func withJSONRouteErrors(mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, pattern := mux.Handler(r); pattern == "" {
			w = &routeErrorWriter{ResponseWriter: w}
		}
		mux.ServeHTTP(w, r)
	})
}

// routeErrorWriter keeps the headers set by the mux, including Allow on a 405,
// and replaces the standard routing error body with the shared JSON response.
type routeErrorWriter struct {
	http.ResponseWriter
	replacedBody bool
}

func (w *routeErrorWriter) WriteHeader(status int) {
	var code response.ErrorCode
	var message string
	switch status {
	case http.StatusNotFound:
		code, message = response.CodeNotFound, response.MessageRouteNotFound
	case http.StatusMethodNotAllowed:
		code, message = response.CodeMethodNotAllowed, response.MessageMethodNotAllowed
	default:
		w.ResponseWriter.WriteHeader(status)
		return
	}

	w.replacedBody = true
	response.Error(w.ResponseWriter, status, code, message)
}

func (w *routeErrorWriter) Write(body []byte) (int, error) {
	if w.replacedBody {
		return len(body), nil
	}
	return w.ResponseWriter.Write(body)
}

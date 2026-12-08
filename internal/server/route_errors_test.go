package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestJSONRouteErrorsWithMultipleMethods(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /objects/{key}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Object-Key", r.PathValue("key"))
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("POST /objects/{key}", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})
	router := withJSONRouteErrors(mux)

	get := httptest.NewRecorder()
	router.ServeHTTP(get, httptest.NewRequest(http.MethodGet, "/objects/photos", nil))
	if key := get.Header().Get("X-Object-Key"); get.Code != http.StatusOK || key != "photos" {
		t.Errorf("GET returned %d and key %q, want 200 and photos", get.Code, key)
	}

	unsupported := httptest.NewRecorder()
	router.ServeHTTP(unsupported, httptest.NewRequest(http.MethodDelete, "/objects/photos", nil))
	if unsupported.Code != http.StatusMethodNotAllowed {
		t.Errorf("DELETE returned %d, want 405", unsupported.Code)
	}
	if allow := unsupported.Header().Get("Allow"); allow != "GET, HEAD, POST" {
		t.Errorf("Allow = %q, want GET, HEAD, POST", allow)
	}
	const want = `{"error":{"code":"METHOD_NOT_ALLOWED","message":"This action is unavailable here."}}`
	if got := unsupported.Body.String(); got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

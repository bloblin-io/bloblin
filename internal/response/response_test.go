package response_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bloblin-io/bloblin/internal/response"
)

func TestSuccessWithUnencodableData(t *testing.T) {
	recorder := httptest.NewRecorder()
	response.Success(recorder, http.StatusCreated, make(chan int))

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", recorder.Code)
	}
	want := `{"error":{"code":"INTERNAL_ERROR","message":"Something went wrong. Try again later."}}`
	if got := recorder.Body.String(); got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

package request_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/bloblin-io/bloblin/internal/request"
	"github.com/bloblin-io/bloblin/internal/response"
)

func TestReadQuery(t *testing.T) {
	type queryDTO struct {
		Page *int    `json:"page"`
		Name *string `json:"name"`
	}

	page, name := 2, "Photo Archive"
	zero, empty := 0, ""
	const message = "Invalid query parameters"

	for _, test := range []struct {
		name string
		raw  string
		want *queryDTO
	}{
		{"omitted fields stay nil", "", &queryDTO{}},
		{"valid fields", "page=2&name=Photo+Archive", &queryDTO{Page: &page, Name: &name}},
		{"explicit empty fields", "page=&name=", &queryDTO{Page: &zero, Name: &empty}},
		{"invalid integer", "page=abc", nil},
		{"malformed escape", "name=%zz", nil},
		{"unknown field", "other=1", nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodGet, "/?"+test.raw, nil)
			query := request.ReadQuery[queryDTO](w, r, message)
			if !reflect.DeepEqual(query, test.want) {
				t.Fatalf("ReadQuery() = %+v, want %+v", query, test.want)
			}
			if test.want == nil {
				var body struct {
					Error struct {
						Code    response.ErrorCode
						Message string
					}
				}
				if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
					t.Fatal(err)
				}
				if w.Code != http.StatusBadRequest || body.Error.Code != response.CodeValidationError || body.Error.Message != message {
					t.Fatalf("unexpected error response: status %d, body %+v", w.Code, body)
				}
			}
		})
	}
}

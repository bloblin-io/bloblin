package bucket_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"object-storage/internal/bucket"
	"object-storage/internal/server"

	"gorm.io/gorm"
)

func TestUpdateBucket(t *testing.T) {
	database := openBucketTestDatabase(t)
	buckets := []bucket.Bucket{
		{ID: 42, Name: "photos", IsPublic: true},
		{ID: 43, Name: "videos", IsPublic: true},
		{ID: 44, Name: "private photos"},
	}
	if err := database.Create(&buckets).Error; err != nil {
		t.Fatal(err)
	}
	router := server.NewRouter(database)

	for _, test := range []struct {
		name   string
		id     string
		body   string
		status int
		code   string
	}{
		{"invalid ID", "0", `{"name":"images"}`, http.StatusBadRequest, "VALIDATION_ERROR"},
		{"invalid JSON", "42", `{"name":`, http.StatusBadRequest, "INVALID_JSON"},
		{"empty update", "42", `{}`, http.StatusBadRequest, "VALIDATION_ERROR"},
		{"empty name", "42", `{"name":""}`, http.StatusBadRequest, "VALIDATION_ERROR"},
		{"blank name", "42", `{"name":"   "}`, http.StatusBadRequest, "VALIDATION_ERROR"},
		{"short name", "42", `{"name":"abc"}`, http.StatusBadRequest, "VALIDATION_ERROR"},
		{"duplicate name", "42", `{"name":"videos","public":false}`, http.StatusConflict, "CONFLICT"},
		{"private bucket", "44", `{"public":true}`, http.StatusNotFound, "NOT_FOUND"},
		{"missing bucket", "45", `{"name":"images"}`, http.StatusNotFound, "NOT_FOUND"},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPatch, "/v1/buckets/"+test.id, strings.NewReader(test.body))
			router.ServeHTTP(response, request)
			assertErrorResponse(t, response, test.status, test.code)
		})
	}

	for _, test := range []struct {
		name     string
		body     string
		wantName string
		public   bool
	}{
		{"same name", `{"name":"photos"}`, "photos", true},
		{"rename", `{"name":"images"}`, "images", true},
		{"make private", `{"public":false}`, "images", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPatch, "/v1/buckets/42", strings.NewReader(test.body))
			router.ServeHTTP(response, request)
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200: %s", response.Code, response.Body.String())
			}
			var body struct {
				Data bucket.Bucket `json:"data"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Data.ID != 42 || body.Data.Name != test.wantName || body.Data.IsPublic != test.public ||
				!body.Data.CreatedAt.Equal(buckets[0].CreatedAt) {
				t.Errorf("updated bucket = %+v, want ID 42, name %q, public %t and original creation time", body.Data, test.wantName, test.public)
			}
		})
	}

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/buckets/42", nil))
	assertErrorResponse(t, response, http.StatusNotFound, "NOT_FOUND")
}

func TestDeleteBucket(t *testing.T) {
	database := openBucketTestDatabase(t)
	buckets := []bucket.Bucket{
		{ID: 42, Name: "photos", IsPublic: true},
		{ID: 43, Name: "private photos"},
	}
	if err := database.Create(&buckets).Error; err != nil {
		t.Fatal(err)
	}
	router := server.NewRouter(database)

	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodDelete, "/v1/buckets/42", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", response.Code, response.Body.String())
	}
	var body struct {
		Data struct {
			ID uint64 `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Data.ID != 42 {
		t.Errorf("deleted bucket ID = %d, want 42", body.Data.ID)
	}
	if err := database.First(&bucket.Bucket{}, 42).Error; !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("lookup after delete = %v, want record not found", err)
	}

	for _, test := range []struct {
		name   string
		id     string
		status int
		code   string
	}{
		{"already deleted", "42", http.StatusNotFound, "NOT_FOUND"},
		{"private bucket", "43", http.StatusNotFound, "NOT_FOUND"},
		{"invalid ID", "0", http.StatusBadRequest, "VALIDATION_ERROR"},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodDelete, "/v1/buckets/"+test.id, nil))
			assertErrorResponse(t, response, test.status, test.code)
		})
	}
	if err := database.First(&bucket.Bucket{}, 43).Error; err != nil {
		t.Fatalf("expected private bucket to remain stored: %v", err)
	}
}

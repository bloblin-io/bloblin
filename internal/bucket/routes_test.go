package bucket_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"object-storage/internal/bucket"
	"object-storage/internal/server"
	"path/filepath"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestBucketResponses(t *testing.T) {
	database := openBucketTestDatabase(t)
	router := server.NewRouter(database)
	for _, test := range []struct {
		name string
		body string
		code string
	}{
		{"empty body", "", "INVALID_JSON"},
		{"malformed JSON", `{"name":`, "INVALID_JSON"},
		{"non-object JSON", `[]`, "INVALID_JSON"},
		{"null body", `null`, "INVALID_JSON"},
		{"missing name", `{"public":true}`, "VALIDATION_ERROR"},
		{"empty name", `{"name":""}`, "VALIDATION_ERROR"},
		{"blank name", `{"name":" \t\u00a0 "}`, "VALIDATION_ERROR"},
		{"name too short", `{"name":"abc"}`, "VALIDATION_ERROR"},
		{"name too long", `{"name":"` + strings.Repeat("\u00e9", 26) + `"}`, "VALIDATION_ERROR"},
		{"non-string name", `{"name":5}`, "INVALID_JSON"},
		{"non-boolean public", `{"name":"photos","public":"true"}`, "INVALID_JSON"},
		{"multiple objects", `{"name":"photos"} {"name":"videos"}`, "INVALID_JSON"},
		{"trailing garbage", `{"name":"photos"} invalid`, "INVALID_JSON"},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/v1/buckets", strings.NewReader(test.body))
			router.ServeHTTP(response, request)

			assertErrorResponse(t, response, http.StatusBadRequest, test.code)
		})
	}

	validRequests := []struct {
		name string
		path string
	}{
		{"Photo Archive", "/v1/buckets"},
		{"abcd", "/v1/buckets/"},
		{strings.Repeat("\u00e9", 25), "/v1/buckets"},
	}
	for _, test := range validRequests {
		body := `{"name":"` + test.name + `","public":true}`
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, test.path, strings.NewReader(body))
		router.ServeHTTP(response, request)
		if response.Code != http.StatusCreated {
			t.Fatalf("name %q returned %d, want 201: %s", test.name, response.Code, response.Body.String())
		}
		if contentType := response.Header().Get("Content-Type"); contentType != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", contentType)
		}
		var result struct {
			Data bucket.Bucket `json:"data"`
		}
		decoder := json.NewDecoder(response.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&result); err != nil {
			t.Fatal(err)
		}
		if result.Data.ID == 0 || result.Data.Name != test.name || !result.Data.IsPublic {
			t.Errorf("expected created public bucket %q, got %+v", test.name, result.Data)
		}
	}

	for _, test := range []struct {
		name   string
		method string
		path   string
		body   string
		status int
		code   string
		allow  string
	}{
		{"duplicate name", http.MethodPost, "/v1/buckets", `{"name":"Photo Archive"}`, http.StatusConflict, "CONFLICT", ""},
		{"unknown route", http.MethodGet, "/v1/missing", "", http.StatusNotFound, "NOT_FOUND", ""},
		{"unknown bucket subpath", http.MethodPost, "/v1/buckets/42/extra", `{"name":"other"}`, http.StatusNotFound, "NOT_FOUND", ""},
		{"POST to bucket ID", http.MethodPost, "/v1/buckets/42", "", http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "DELETE, GET, HEAD, PATCH"},
		{"unsupported method", http.MethodGet, "/v1/buckets/", "", http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", http.MethodPost},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
			router.ServeHTTP(response, request)

			assertErrorResponse(t, response, test.status, test.code)
			if got := response.Header().Get("Allow"); got != test.allow {
				t.Errorf("Allow = %q, want %q", got, test.allow)
			}
		})
	}

	var buckets []bucket.Bucket
	if err := database.Order("id").Find(&buckets).Error; err != nil {
		t.Fatal(err)
	}
	if len(buckets) != len(validRequests) {
		t.Fatalf("expected only the valid bucket names to be saved, got %+v", buckets)
	}
	for index, saved := range buckets {
		if saved.Name != validRequests[index].name || !saved.IsPublic {
			t.Errorf("expected public bucket %q, got %+v", validRequests[index].name, saved)
		}
	}
}

func TestCreateBucketLookupErrors(t *testing.T) {
	database := openBucketTestDatabase(t)
	router := server.NewRouter(database)
	const body = `{"name":"photos"}`

	t.Run("canceled lookup", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		request := httptest.NewRequestWithContext(ctx, http.MethodPost, "/v1/buckets", strings.NewReader(body))
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		assertErrorResponse(t, response, http.StatusInternalServerError, "INTERNAL_ERROR")
	})

	t.Run("database failure", func(t *testing.T) {
		if err := database.Migrator().DropTable(&bucket.Bucket{}); err != nil {
			t.Fatal(err)
		}
		request := httptest.NewRequest(http.MethodPost, "/v1/buckets", strings.NewReader(body))
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		assertErrorResponse(t, response, http.StatusInternalServerError, "INTERNAL_ERROR")
	})
}

func TestFindBucketResponses(t *testing.T) {
	database := openBucketTestDatabase(t)
	saved := bucket.Bucket{ID: 42, Name: "photos", IsPublic: true}
	if err := database.Create(&saved).Error; err != nil {
		t.Fatal(err)
	}
	if err := database.Create(&bucket.Bucket{ID: 43, Name: "private photos"}).Error; err != nil {
		t.Fatal(err)
	}
	router := server.NewRouter(database)

	t.Run("found bucket", func(t *testing.T) {
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/buckets/42", nil))
		if response.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", response.Code, response.Body.String())
		}
		var body struct {
			Data bucket.Bucket `json:"data"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body.Data.ID != saved.ID || body.Data.Name != saved.Name || body.Data.IsPublic != saved.IsPublic {
			t.Errorf("data = %+v, want bucket %+v", body.Data, saved)
		}
	})

	for _, test := range []struct {
		id     string
		status int
		code   string
	}{
		{"invalid", http.StatusBadRequest, "VALIDATION_ERROR"},
		{"0", http.StatusBadRequest, "VALIDATION_ERROR"},
		{"-1", http.StatusBadRequest, "VALIDATION_ERROR"},
		{"9223372036854775808", http.StatusBadRequest, "VALIDATION_ERROR"},
		{"9223372036854775807", http.StatusNotFound, "NOT_FOUND"},
		{"43", http.StatusNotFound, "NOT_FOUND"},
		{"44", http.StatusNotFound, "NOT_FOUND"},
	} {
		t.Run(test.id, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/buckets/"+test.id, nil))
			assertErrorResponse(t, response, test.status, test.code)
		})
	}

	t.Run("canceled lookup", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		response := httptest.NewRecorder()
		request := httptest.NewRequestWithContext(ctx, http.MethodGet, "/v1/buckets/42", nil)
		router.ServeHTTP(response, request)
		assertErrorResponse(t, response, http.StatusInternalServerError, "INTERNAL_ERROR")
	})

	t.Run("database failure", func(t *testing.T) {
		if err := database.Migrator().DropTable(&bucket.Bucket{}); err != nil {
			t.Fatal(err)
		}
		response := httptest.NewRecorder()
		router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/v1/buckets/42", nil))
		assertErrorResponse(t, response, http.StatusInternalServerError, "INTERNAL_ERROR")
	})
}

func openBucketTestDatabase(t *testing.T) *gorm.DB {
	t.Helper()
	database, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "storage.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	connection, err := database.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { connection.Close() })
	if err := database.AutoMigrate(&bucket.Bucket{}); err != nil {
		t.Fatal(err)
	}
	return database
}

func assertErrorResponse(t *testing.T, response *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if response.Code != status {
		t.Fatalf("status = %d, want %d: %s", response.Code, status, response.Body.String())
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", contentType)
	}
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	decoder := json.NewDecoder(response.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		t.Fatal(err)
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		t.Fatalf("expected EOF after the JSON response, got %v", err)
	}
	if body.Error.Code != code || body.Error.Message == "" {
		t.Errorf("expected code %q and a message, got %+v", code, body.Error)
	}
}

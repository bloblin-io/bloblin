package server_test

import (
	"encoding/json"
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

func TestCreateBucketValidation(t *testing.T) {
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

	router := server.NewRouter(database)
	for _, test := range []struct {
		name string
		body string
	}{
		{"empty body", ""},
		{"malformed JSON", `{"name":`},
		{"non-object JSON", `[]`},
		{"null body", `null`},
		{"missing name", `{"public":true}`},
		{"empty name", `{"name":""}`},
		{"blank name", `{"name":" \t\u00a0 "}`},
		{"name too short", `{"name":"abc"}`},
		{"name too long", `{"name":"` + strings.Repeat("\u00e9", 26) + `"}`},
		{"non-string name", `{"name":5}`},
		{"non-boolean public", `{"name":"photos","public":"true"}`},
		{"multiple objects", `{"name":"photos"} {"name":"videos"}`},
		{"trailing garbage", `{"name":"photos"} invalid`},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/v1/buckets", strings.NewReader(test.body))
			router.ServeHTTP(response, request)

			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400: %s", response.Code, response.Body.String())
			}
			if contentType := response.Header().Get("Content-Type"); contentType != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", contentType)
			}
			var body map[string]string
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body["status"] != "Failed" || body["message"] == "" {
				t.Errorf("expected an error status and message, got %v", body)
			}
		})
	}

	validNames := []string{"Photo Archive", "abcd", strings.Repeat("\u00e9", 25)}
	for _, name := range validNames {
		body := `{"name":"` + name + `","public":true}`
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/v1/buckets", strings.NewReader(body))
		router.ServeHTTP(response, request)
		if response.Code != http.StatusCreated {
			t.Fatalf("name %q returned %d, want 201: %s", name, response.Code, response.Body.String())
		}
	}

	var buckets []bucket.Bucket
	if err := database.Order("id").Find(&buckets).Error; err != nil {
		t.Fatal(err)
	}
	if len(buckets) != len(validNames) {
		t.Fatalf("expected only the valid bucket names to be saved, got %+v", buckets)
	}
	for index, saved := range buckets {
		if saved.Name != validNames[index] || !saved.IsPublic {
			t.Errorf("expected public bucket %q, got %+v", validNames[index], saved)
		}
	}
}

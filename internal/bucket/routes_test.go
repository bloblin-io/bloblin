package bucket_test

import (
	"context"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bloblin-io/bloblin/internal/auth"
	"github.com/bloblin-io/bloblin/internal/bucket"
	"github.com/bloblin-io/bloblin/internal/db"
	"github.com/bloblin-io/bloblin/internal/response"
	"github.com/bloblin-io/bloblin/internal/server"
	"github.com/bloblin-io/bloblin/internal/user"

	"gorm.io/gorm"
)

const bucketTestUserID = 1

func TestBucketResponses(t *testing.T) {
	database := openBucketTestDatabase(t)
	router, tokens := newBucketTestRouter(t, database)
	authorization := bucketTestAuthorization(t, tokens, bucketTestUserID)
	for _, test := range []struct {
		name string
		body string
		code string
	}{
		{"empty body", "", "INVALID_JSON"},
		{"malformed JSON", `{"name":`, "INVALID_JSON"},
		{"non-object JSON", `[]`, "INVALID_JSON"},
		{"null body", `null`, "INVALID_JSON"},
		{"missing name", `{}`, "VALIDATION_ERROR"},
		{"empty name", `{"name":""}`, "VALIDATION_ERROR"},
		{"blank name", `{"name":" \t\u00a0 "}`, "VALIDATION_ERROR"},
		{"name too short", `{"name":"abc"}`, "VALIDATION_ERROR"},
		{"name too long", `{"name":"` + strings.Repeat("\u00e9", 26) + `"}`, "VALIDATION_ERROR"},
		{"non-string name", `{"name":5}`, "INVALID_JSON"},
		{"multiple objects", `{"name":"photos"} {"name":"videos"}`, "INVALID_JSON"},
		{"trailing garbage", `{"name":"photos"} invalid`, "INVALID_JSON"},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/v1/buckets", strings.NewReader(test.body))
			request.Header.Set("Authorization", authorization)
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
		body := `{"name":"` + test.name + `","userId":2}`
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, test.path, strings.NewReader(body))
		request.Header.Set("Authorization", authorization)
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
		if result.Data.ID == 0 || result.Data.UserID != bucketTestUserID || result.Data.Name != test.name {
			t.Errorf("expected created bucket %q, got %+v", test.name, result.Data)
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
			request.Header.Set("Authorization", authorization)
			router.ServeHTTP(response, request)

			assertErrorResponse(t, response, test.status, test.code)
			if got := response.Header().Get("Allow"); got != test.allow {
				t.Errorf("Allow = %q, want %q", got, test.allow)
			}
		})
	}

	var owner user.User
	if err := database.Preload("Buckets", func(query *gorm.DB) *gorm.DB {
		return query.Order("id")
	}).First(&owner, bucketTestUserID).Error; err != nil {
		t.Fatal(err)
	}
	if len(owner.Buckets) != len(validRequests) {
		t.Fatalf("expected all valid buckets to belong to the test user, got %+v", owner.Buckets)
	}
	for index, saved := range owner.Buckets {
		if saved.UserID != owner.ID || saved.Name != validRequests[index].name {
			t.Errorf("expected bucket %q, got %+v", validRequests[index].name, saved)
		}
	}
}

func TestCreateBucketLookupErrors(t *testing.T) {
	database := openBucketTestDatabase(t)
	router, tokens := newBucketTestRouter(t, database)
	authorization := bucketTestAuthorization(t, tokens, bucketTestUserID)
	const body = `{"name":"photos"}`

	t.Run("canceled lookup", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		request := httptest.NewRequestWithContext(ctx, http.MethodPost, "/v1/buckets", strings.NewReader(body))
		request.Header.Set("Authorization", authorization)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		assertErrorResponse(t, response, http.StatusInternalServerError, "INTERNAL_ERROR")
	})

	t.Run("database failure", func(t *testing.T) {
		if err := database.Migrator().DropTable(&bucket.Bucket{}); err != nil {
			t.Fatal(err)
		}
		request := httptest.NewRequest(http.MethodPost, "/v1/buckets", strings.NewReader(body))
		request.Header.Set("Authorization", authorization)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		assertErrorResponse(t, response, http.StatusInternalServerError, "INTERNAL_ERROR")
	})
}

func TestFindBucketResponses(t *testing.T) {
	database := openBucketTestDatabase(t)
	saved := bucket.Bucket{ID: 42, UserID: bucketTestUserID, Name: "photos"}
	if err := database.Create(&saved).Error; err != nil {
		t.Fatal(err)
	}
	router, tokens := newBucketTestRouter(t, database)
	authorization := bucketTestAuthorization(t, tokens, bucketTestUserID)

	t.Run("found bucket", func(t *testing.T) {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/v1/buckets/42", nil)
		request.Header.Set("Authorization", authorization)
		router.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200: %s", response.Code, response.Body.String())
		}
		var body struct {
			Data struct {
				ID   uint   `json:"id"`
				Name string `json:"name"`
				User struct {
					ID       uint   `json:"id"`
					Username string `json:"username"`
				} `json:"user"`
				CreatedAt time.Time `json:"createdAt"`
			} `json:"data"`
		}
		decoder := json.NewDecoder(response.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.Data.ID != saved.ID || body.Data.Name != saved.Name || !body.Data.CreatedAt.Equal(saved.CreatedAt) {
			t.Errorf("data = %+v, want bucket %+v", body.Data, saved)
		}
		if body.Data.User.ID != saved.UserID || body.Data.User.Username != "owner" {
			t.Errorf("user = %+v, want ID %d and username owner", body.Data.User, saved.UserID)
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
	} {
		t.Run(test.id, func(t *testing.T) {
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/v1/buckets/"+test.id, nil)
			request.Header.Set("Authorization", authorization)
			router.ServeHTTP(response, request)
			assertErrorResponse(t, response, test.status, test.code)
		})
	}

	t.Run("canceled lookup", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		response := httptest.NewRecorder()
		request := httptest.NewRequestWithContext(ctx, http.MethodGet, "/v1/buckets/42", nil)
		request.Header.Set("Authorization", authorization)
		router.ServeHTTP(response, request)
		assertErrorResponse(t, response, http.StatusInternalServerError, "INTERNAL_ERROR")
	})

	t.Run("database failure", func(t *testing.T) {
		if err := database.Migrator().DropTable(&bucket.Bucket{}); err != nil {
			t.Fatal(err)
		}
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/v1/buckets/42", nil)
		request.Header.Set("Authorization", authorization)
		router.ServeHTTP(response, request)
		assertErrorResponse(t, response, http.StatusInternalServerError, "INTERNAL_ERROR")
	})
}

func TestBucketAccess(t *testing.T) {
	database := openBucketTestDatabase(t)
	other := user.User{Username: "other"}
	if err := database.Create(&other).Error; err != nil {
		t.Fatal(err)
	}
	buckets := []bucket.Bucket{
		{ID: 42, UserID: bucketTestUserID, Name: "photos"},
		{ID: 43, UserID: other.ID, Name: "videos"},
	}
	if err := database.Create(&buckets).Error; err != nil {
		t.Fatal(err)
	}
	router, tokens := newBucketTestRouter(t, database)
	ownerToken := bucketTestAuthorization(t, tokens, bucketTestUserID)
	otherToken := bucketTestAuthorization(t, tokens, other.ID)
	for _, test := range []struct {
		name, method, path, body, authorization string
		status                                  int
		code                                    string
	}{
		{"anonymous creation", http.MethodPost, "/v1/buckets", `{"name":"photos"}`, "", http.StatusUnauthorized, "UNAUTHORIZED"},
		{"anonymous read", http.MethodGet, "/v1/buckets/42", "", "", http.StatusUnauthorized, "UNAUTHORIZED"},
		{"anonymous HEAD", http.MethodHead, "/v1/buckets/42", "", "", http.StatusUnauthorized, "UNAUTHORIZED"},
		{"anonymous update", http.MethodPatch, "/v1/buckets/42", `{"name":"images"}`, "", http.StatusUnauthorized, "UNAUTHORIZED"},
		{"anonymous deletion", http.MethodDelete, "/v1/buckets/42", "", "", http.StatusUnauthorized, "UNAUTHORIZED"},
		{"non-owner read", http.MethodGet, "/v1/buckets/42", "", otherToken, http.StatusNotFound, "NOT_FOUND"},
		{"non-owner update", http.MethodPatch, "/v1/buckets/42", `{"name":"images"}`, otherToken, http.StatusNotFound, "NOT_FOUND"},
		{"non-owner deletion", http.MethodDelete, "/v1/buckets/42", "", otherToken, http.StatusNotFound, "NOT_FOUND"},
		{"owner read", http.MethodGet, "/v1/buckets/42", "", ownerToken, http.StatusOK, ""},
		{"owner HEAD", http.MethodHead, "/v1/buckets/42", "", ownerToken, http.StatusOK, ""},
		{"second user reads own bucket", http.MethodGet, "/v1/buckets/43", "", otherToken, http.StatusOK, ""},
		{"owner missing bucket", http.MethodGet, "/v1/buckets/44", "", ownerToken, http.StatusNotFound, "NOT_FOUND"},
	} {
		t.Run(test.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
			if test.authorization != "" {
				r.Header.Set("Authorization", test.authorization)
			}
			router.ServeHTTP(w, r)
			if test.code != "" {
				assertErrorResponse(t, w, test.status, test.code)
				return
			}
			if w.Code != test.status {
				t.Fatalf("got status %d, want %d: %s", w.Code, test.status, w.Body)
			}
			if w.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("authenticated read must set Cache-Control: no-store")
			}
		})
	}
}

func TestFindAllBuckets(t *testing.T) {
	database := openBucketTestDatabase(t)
	other := user.User{Username: "other"}
	if err := database.Create(&other).Error; err != nil {
		t.Fatal(err)
	}
	earlier := time.Date(2026, time.December, 9, 8, 0, 0, 0, time.UTC)
	later := earlier.Add(time.Hour)
	east := time.FixedZone("UTC+2", 2*60*60)
	buckets := []bucket.Bucket{
		{ID: 44, UserID: bucketTestUserID, Name: "photo-archive", CreatedAt: later},
		{ID: 42, UserID: bucketTestUserID, Name: "photos", CreatedAt: earlier.In(east)},
		{ID: 43, UserID: other.ID, Name: "photo-private"},
		{ID: 45, UserID: bucketTestUserID, Name: "videos", CreatedAt: earlier},
	}
	if err := database.Create(&buckets).Error; err != nil {
		t.Fatal(err)
	}
	router, tokens := newBucketTestRouter(t, database)
	authorization := bucketTestAuthorization(t, tokens, bucketTestUserID)
	get := func(query, token string) *httptest.ResponseRecorder {
		response := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/v1/buckets"+query, nil)
		if token != "" {
			request.Header.Set("Authorization", token)
		}
		router.ServeHTTP(response, request)
		return response
	}

	for _, test := range []struct {
		name, query string
		want        []uint
		meta        response.PaginationMeta
	}{
		{"owned buckets in ID order", "", []uint{42, 44, 45},
			response.PaginationMeta{Page: 1, PageSize: 25, TotalPages: 1, Total: 3}},
		{"ascending ID sort", "?sort=id:asc", []uint{42, 44, 45},
			response.PaginationMeta{Page: 1, PageSize: 25, TotalPages: 1, Total: 3}},
		{"descending ID sort", "?sort=id:desc", []uint{45, 44, 42},
			response.PaginationMeta{Page: 1, PageSize: 25, TotalPages: 1, Total: 3}},
		{"sort field without a direction", "?sort=name", []uint{44, 42, 45},
			response.PaginationMeta{Page: 1, PageSize: 25, TotalPages: 1, Total: 3}},
		{"ascending name sort before paging search results", "?sort=name:asc&search=photo&page=2&limit=1", []uint{42},
			response.PaginationMeta{Page: 2, PageSize: 1, TotalPages: 2, Total: 2, HasPreviousPage: true}},
		{"descending name sort before paging search results", "?sort=name:desc&search=photo&page=2&limit=1", []uint{44},
			response.PaginationMeta{Page: 2, PageSize: 1, TotalPages: 2, Total: 2, HasPreviousPage: true}},
		{"ascending creation time with ID as a tie-breaker", "?sort=createdAt:asc", []uint{42, 45, 44},
			response.PaginationMeta{Page: 1, PageSize: 25, TotalPages: 1, Total: 3}},
		{"descending creation time with ID as a tie-breaker", "?sort=createdAt:desc", []uint{44, 42, 45},
			response.PaginationMeta{Page: 1, PageSize: 25, TotalPages: 1, Total: 3}},
		{"search prefix", "?search=photo", []uint{42, 44},
			response.PaginationMeta{Page: 1, PageSize: 25, TotalPages: 1, Total: 2}},
		{"page size with a partial last page", "?limit=2", []uint{42, 44},
			response.PaginationMeta{Page: 1, PageSize: 2, TotalPages: 2, Total: 3, HasNextPage: true}},
		{"second page of search results", "?search=photo&page=2&limit=1", []uint{44},
			response.PaginationMeta{Page: 2, PageSize: 1, TotalPages: 2, Total: 2, HasPreviousPage: true}},
		{"matches only another owner's bucket", "?search=photo-private", nil,
			response.PaginationMeta{Page: 1, PageSize: 25}},
		{"page beyond matches", "?page=5&limit=1", nil,
			response.PaginationMeta{Page: 5, PageSize: 1, TotalPages: 3, Total: 3}},
	} {
		t.Run(test.name, func(t *testing.T) {
			recorder := get(test.query, authorization)
			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200: %s", recorder.Code, recorder.Body)
			}
			var body struct {
				Data []struct {
					ID   uint
					User struct {
						ID       uint
						Username string
					}
				}
				Meta response.PaginationMeta
			}
			if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body.Meta != test.meta {
				t.Errorf("meta = %+v, want %+v", body.Meta, test.meta)
			}
			if body.Data == nil {
				t.Fatal("expected data to be an array")
			}
			ids := make([]uint, 0, len(body.Data))
			for _, item := range body.Data {
				ids = append(ids, item.ID)
				if item.User.ID != bucketTestUserID || item.User.Username != "owner" {
					t.Errorf("bucket %d has unexpected owner: %+v", item.ID, item.User)
				}
			}
			if !slices.Equal(ids, test.want) {
				t.Errorf("bucket IDs = %v, want %v", ids, test.want)
			}
		})
	}

	assertErrorResponse(t, get("", ""), http.StatusUnauthorized, "UNAUTHORIZED")
	for _, query := range []string{"?sort=userId:desc", "?sort=", "?sort=:desc", "?sort=name:", "?sort=name:up", "?sort=name:asc:desc"} {
		t.Run(query, func(t *testing.T) {
			assertErrorResponse(t, get(query, authorization), http.StatusBadRequest, "VALIDATION_ERROR")
		})
	}
	overflowingPage := strconv.Itoa(math.MaxInt/25 + 2)
	assertErrorResponse(t, get("?page="+overflowingPage+"&limit=25", authorization), http.StatusBadRequest, "VALIDATION_ERROR")
}

func newBucketTestRouter(t *testing.T, database *gorm.DB) (http.Handler, *auth.JWT) {
	t.Helper()
	tokens, err := auth.NewJWT("bucket-tests-only-signing-secret")
	if err != nil {
		t.Fatal(err)
	}
	return server.NewRouter(database, tokens), tokens
}

func bucketTestAuthorization(t *testing.T, tokens *auth.JWT, id uint) string {
	t.Helper()
	token, err := tokens.Issue(id)
	if err != nil {
		t.Fatal(err)
	}
	return "Bearer " + token
}

func openBucketTestDatabase(t *testing.T) *gorm.DB {
	t.Helper()
	t.Setenv("SQLITE_DB_FILE", filepath.Join(t.TempDir(), "storage.db"))
	database := db.Connect()
	connection, err := database.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { connection.Close() })
	if err := db.Init(database); err != nil {
		t.Fatal(err)
	}
	if err := database.Create(&user.User{ID: bucketTestUserID, Username: "owner"}).Error; err != nil {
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

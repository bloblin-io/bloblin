package user_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bloblin-io/bloblin/internal/auth"
	"github.com/bloblin-io/bloblin/internal/bucket"
	"github.com/bloblin-io/bloblin/internal/db"
	"github.com/bloblin-io/bloblin/internal/server"
	"github.com/bloblin-io/bloblin/internal/user"
	"gorm.io/gorm"
)

func newAuthTestRouter(t *testing.T) (http.Handler, *gorm.DB) {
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
	tokens, err := auth.NewJWT("user-tests-only-signing-secret-key")
	if err != nil {
		t.Fatal(err)
	}
	return server.NewRouter(database, tokens), database
}

func TestSignupAndLogin(t *testing.T) {
	router, database := newAuthTestRouter(t)
	legacy := user.User{Username: "legacy"}
	if err := database.Create(&legacy).Error; err != nil {
		t.Fatal(err)
	}
	post := func(path, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
		return w
	}

	const password = "a long password 🦉"
	const credentials = `{"username":"alice","password":"` + password + `"}`
	const signupPath = "/v1/auth/signup"
	const loginPath = "/v1/auth/login"
	signup := readSession(t, post(signupPath, credentials), http.StatusCreated)
	signupUser := signup.User
	if signupUser.ID == 0 || signupUser.Username != "alice" {
		t.Fatalf("unexpected signup user: %+v", signupUser)
	}

	var stored user.User
	if err := database.First(&stored, signupUser.ID).Error; err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(stored.PasswordHash, "$argon2id$") || strings.Contains(stored.PasswordHash, password) {
		t.Fatal("signup must store only an Argon2id password hash")
	}

	const invalidCredentials = "The username or password is incorrect."
	for _, test := range []struct {
		name, path, body, code, message string
		status                          int
	}{
		{"duplicate username", signupPath, credentials, "CONFLICT", "That username is already in use.", http.StatusConflict},
		{"mixed-case signup username", signupPath, strings.Replace(credentials, `"alice"`, `"Alice"`, 1),
			"VALIDATION_ERROR", "Username must be lowercase.", http.StatusBadRequest},
		{"short password", signupPath, `{"username":"other","password":"short"}`,
			"VALIDATION_ERROR", "Password must be at least 8 characters in length.", http.StatusBadRequest},
		{"malformed login", loginPath, `{"username":`,
			"INVALID_JSON", "Check your sign-in details and try again.", http.StatusBadRequest},
		{"multiple login inputs", loginPath, credentials + `{}`,
			"INVALID_JSON", "Check your sign-in details and try again.", http.StatusBadRequest},
		{"wrong password", loginPath, `{"username":"alice","password":"incorrect password"}`,
			"UNAUTHORIZED", invalidCredentials, http.StatusUnauthorized},
		{"unknown username", loginPath, `{"username":"other","password":"incorrect password"}`,
			"UNAUTHORIZED", invalidCredentials, http.StatusUnauthorized},
		{"legacy username", loginPath, `{"username":"legacy","password":"incorrect password"}`,
			"UNAUTHORIZED", invalidCredentials, http.StatusUnauthorized},
	} {
		t.Run(test.name, func(t *testing.T) {
			w := post(test.path, test.body)
			var result struct {
				Error struct {
					Code    string
					Message string
				}
			}
			if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if w.Code != test.status || result.Error.Code != test.code {
				t.Fatalf("got %d %s, want %d %s", w.Code, w.Body, test.status, test.code)
			}
			if result.Error.Message != test.message {
				t.Errorf("message = %q, want %q", result.Error.Message, test.message)
			}
		})
	}

	login := readSession(t, post(loginPath, credentials), http.StatusOK)
	loginUser := login.User
	if loginUser.ID != signupUser.ID || loginUser.Username != signupUser.Username {
		t.Fatalf("login returned a different user: %+v", loginUser)
	}

	legacyWithPassword := user.User{Username: "LegacyOwner", PasswordHash: stored.PasswordHash}
	if err := database.Create(&legacyWithPassword).Error; err != nil {
		t.Fatal(err)
	}
	legacyCredentials := strings.Replace(credentials, `"alice"`, `"LegacyOwner"`, 1)
	legacyLogin := readSession(t, post(loginPath, legacyCredentials), http.StatusOK)
	if legacyLogin.User.ID != legacyWithPassword.ID {
		t.Fatalf("legacy login returned a different user: %+v", legacyLogin.User)
	}

	for _, session := range []struct {
		token  string
		bucket string
	}{
		{signup.AccessToken, "photos"},
		{login.AccessToken, "videos"},
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, "/v1/buckets", strings.NewReader(`{"name":"`+session.bucket+`"}`))
		r.Header.Set("Authorization", "Bearer "+session.token)
		router.ServeHTTP(w, r)
		var result struct{ Data bucket.Bucket }
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if w.Code != http.StatusCreated || result.Data.UserID != signupUser.ID {
			t.Fatalf("authenticated bucket creation returned %d: %s", w.Code, w.Body)
		}
	}
}

type authSession struct {
	User          user.User
	AccessToken   string
	RefreshCookie *http.Cookie `json:"-"`
}

func readSession(t *testing.T, w *httptest.ResponseRecorder, status int) authSession {
	t.Helper()
	if w.Code != status || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("expected status %d and no-store, got %d %s", status, w.Code, w.Body)
	}
	var result struct{ Data authSession }
	decoder := json.NewDecoder(w.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&result); err != nil {
		t.Fatal(err)
	}
	if result.Data.AccessToken == "" {
		t.Fatal("session response is missing the access token")
	}
	result.Data.RefreshCookie = readRefreshCookie(t, w)
	if result.Data.RefreshCookie.Value == "" || !result.Data.RefreshCookie.Expires.After(time.Now()) {
		t.Fatal("session response must set an unexpired refresh cookie")
	}
	return result.Data
}

func readRefreshCookie(t *testing.T, w *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	cookies := w.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected one refresh cookie, got %d cookies", len(cookies))
	}
	cookie := cookies[0]
	if cookie.Name != refreshCookieName || cookie.Path != refreshPath || cookie.Domain != "" ||
		!cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteStrictMode {
		t.Fatal("refresh cookie must be host-only, HttpOnly, Secure, SameSite=Strict, and scoped to refresh")
	}
	return cookie
}

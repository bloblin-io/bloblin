package user_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/bloblin-io/bloblin/internal/user"
)

const (
	credentials       = `{"username":"alice","password":"old-password"}`
	newLogin          = `{"username":"alice","password":"new-password"}`
	resetBody         = `{"currentPassword":"old-password","newPassword":"new-password"}`
	signupPath        = "/v1/auth/signup"
	loginPath         = "/v1/auth/login"
	refreshPath       = "/v1/auth/refresh"
	logoutPath        = "/v1/auth/logout"
	resetPath         = "/v1/auth/reset-password"
	bucketsPath       = "/v1/buckets"
	refreshCookieName = "refresh_token"
)

func TestRefreshAndLogout(t *testing.T) {
	router, database := newAuthTestRouter(t)
	signup := readSession(t, authRequest(router, http.MethodPost, signupPath, "", credentials), http.StatusCreated)
	login := readSession(t, authRequest(router, http.MethodPost, loginPath, "", credentials), http.StatusOK)
	other := readSession(t, authRequest(router, http.MethodPost, signupPath, "", `{"username":"bob","password":"other-password"}`), http.StatusCreated)

	var stored user.RefreshToken
	digest := sha256.Sum256([]byte(signup.RefreshCookie.Value))
	if err := database.Where("token_hash = ?", hex.EncodeToString(digest[:])).Take(&stored).Error; err != nil {
		t.Fatal(err)
	}
	if stored.UserID != signup.User.ID || stored.ExpiresAt != signup.RefreshCookie.Expires.Unix() {
		t.Fatal("refresh cookie expiration must match the stored credential for the user")
	}

	wantStatus(t, authRequest(router, http.MethodGet, bucketsPath, signup.RefreshCookie.Value, ""), http.StatusUnauthorized)
	wantStatus(t, refreshRequest(router, signup.AccessToken), http.StatusUnauthorized)
	wantStatus(t, refreshRequest(router, ""), http.StatusUnauthorized)
	wantStatus(t, authRequest(router, http.MethodPost, refreshPath, "", `{"refreshToken":"`+signup.RefreshCookie.Value+`"}`), http.StatusUnauthorized)
	rotated := readSession(t, refreshRequest(router, signup.RefreshCookie.Value), http.StatusOK)
	if rotated.User.ID != signup.User.ID || rotated.AccessToken == signup.AccessToken || rotated.RefreshCookie.Value == signup.RefreshCookie.Value {
		t.Fatal("refresh must issue a new token pair for the same user")
	}
	if !rotated.RefreshCookie.Expires.Equal(signup.RefreshCookie.Expires) {
		t.Fatal("refresh must preserve the original cookie expiry")
	}
	replay := refreshRequest(router, signup.RefreshCookie.Value)
	wantStatus(t, replay, http.StatusUnauthorized)
	if replay.Header().Get("Set-Cookie") != "" {
		t.Fatal("a failed refresh must leave a concurrently rotated cookie intact")
	}
	wantStatus(t, authRequest(router, http.MethodGet, bucketsPath, rotated.AccessToken, ""), http.StatusOK)

	logout := authRequest(router, http.MethodPost, logoutPath, rotated.AccessToken, "")
	wantSuccessMessage(t, logout, "You have been signed out of all sessions.")
	wantClearedRefreshCookie(t, logout)
	wantStatus(t, authRequest(router, http.MethodPost, resetPath, rotated.AccessToken, `{"currentPassword":`), http.StatusUnauthorized)
	for _, session := range []authSession{signup, rotated, login} {
		w := authRequest(router, http.MethodGet, bucketsPath, session.AccessToken, "")
		wantStatus(t, w, http.StatusUnauthorized)
		if w.Header().Get("WWW-Authenticate") != "Bearer" {
			t.Fatal("revoked access token must receive a Bearer challenge")
		}
		wantStatus(t, refreshRequest(router, session.RefreshCookie.Value), http.StatusUnauthorized)
	}
	wantStatus(t, authRequest(router, http.MethodGet, bucketsPath, other.AccessToken, ""), http.StatusOK)
	wantStatus(t, refreshRequest(router, other.RefreshCookie.Value), http.StatusOK)

	newSession := readSession(t, authRequest(router, http.MethodPost, loginPath, "", credentials), http.StatusOK)
	if newSession.User.LastLogoutAt == nil {
		t.Fatal("expected a persisted lastLogoutAt on the user")
	}
	wantStatus(t, authRequest(router, http.MethodGet, bucketsPath, newSession.AccessToken, ""), http.StatusOK)
	wantStatus(t, authRequest(router, http.MethodPost, logoutPath, newSession.AccessToken, ""), http.StatusOK)
}

func TestExpiredAndConcurrentRefresh(t *testing.T) {
	router, database := newAuthTestRouter(t)
	signup := readSession(t, authRequest(router, http.MethodPost, signupPath, "", credentials), http.StatusCreated)
	if err := database.Model(&user.RefreshToken{}).Where("user_id = ?", signup.User.ID).
		Update("expires_at", time.Now().Add(-time.Second).Unix()).Error; err != nil {
		t.Fatal(err)
	}
	wantStatus(t, refreshRequest(router, signup.RefreshCookie.Value), http.StatusUnauthorized)

	login := readSession(t, authRequest(router, http.MethodPost, loginPath, "", credentials), http.StatusOK)
	results := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() { results <- refreshRequest(router, login.RefreshCookie.Value) }()
	}
	first, second := <-results, <-results
	if first.Code != http.StatusOK {
		first, second = second, first
	}
	rotated := readSession(t, first, http.StatusOK)
	wantStatus(t, second, http.StatusUnauthorized)
	wantStatus(t, refreshRequest(router, rotated.RefreshCookie.Value), http.StatusOK)
}

func TestLogoutRacingRefresh(t *testing.T) {
	router, _ := newAuthTestRouter(t)
	signup := readSession(t, authRequest(router, http.MethodPost, signupPath, "", credentials), http.StatusCreated)
	refreshed := make(chan *httptest.ResponseRecorder, 1)
	go func() { refreshed <- refreshRequest(router, signup.RefreshCookie.Value) }()
	logout := authRequest(router, http.MethodPost, logoutPath, signup.AccessToken, "")
	result := <-refreshed
	wantStatus(t, logout, http.StatusOK)
	if result.Code == http.StatusOK {
		rotated := readSession(t, result, http.StatusOK)
		wantStatus(t, authRequest(router, http.MethodGet, bucketsPath, rotated.AccessToken, ""), http.StatusUnauthorized)
		wantStatus(t, refreshRequest(router, rotated.RefreshCookie.Value), http.StatusUnauthorized)
	} else {
		wantStatus(t, result, http.StatusUnauthorized)
	}
	wantStatus(t, refreshRequest(router, signup.RefreshCookie.Value), http.StatusUnauthorized)
}

func TestResetPasswordRevokesSessions(t *testing.T) {
	router, _ := newAuthTestRouter(t)
	signup := readSession(t, authRequest(router, http.MethodPost, signupPath, "", credentials), http.StatusCreated)
	login := readSession(t, authRequest(router, http.MethodPost, loginPath, "", credentials), http.StatusOK)
	wantStatus(t, authRequest(router, http.MethodPost, resetPath, "", resetBody), http.StatusUnauthorized)
	wantStatus(t, authRequest(router, http.MethodPost, resetPath, login.AccessToken,
		strings.Replace(resetBody, "old-password", "wrong-password", 1)), http.StatusUnauthorized)
	wantStatus(t, authRequest(router, http.MethodPost, resetPath, login.AccessToken,
		strings.Replace(resetBody, "new-password", "short", 1)), http.StatusBadRequest)
	wantStatus(t, authRequest(router, http.MethodGet, bucketsPath, login.AccessToken, ""), http.StatusOK)

	reset := authRequest(router, http.MethodPost, resetPath, login.AccessToken, resetBody)
	wantSuccessMessage(t, reset, "Your password has been reset. Sign in again to continue.")
	wantClearedRefreshCookie(t, reset)
	for _, session := range []authSession{signup, login} {
		wantStatus(t, authRequest(router, http.MethodGet, bucketsPath, session.AccessToken, ""), http.StatusUnauthorized)
		wantStatus(t, refreshRequest(router, session.RefreshCookie.Value), http.StatusUnauthorized)
	}
	wantStatus(t, authRequest(router, http.MethodPost, loginPath, "", credentials), http.StatusUnauthorized)
	newSession := readSession(t, authRequest(router, http.MethodPost, loginPath, "", newLogin), http.StatusOK)
	wantStatus(t, authRequest(router, http.MethodGet, bucketsPath, newSession.AccessToken, ""), http.StatusOK)
	wantStatus(t, refreshRequest(router, newSession.RefreshCookie.Value), http.StatusOK)
}

func TestPasswordResetCannotRevokeNewerSessions(t *testing.T) {
	router, _ := newAuthTestRouter(t)
	signup := readSession(t, authRequest(router, http.MethodPost, signupPath, "", credentials), http.StatusCreated)
	body := strings.NewReader(resetBody)
	var newSession authSession
	r := httptest.NewRequest(http.MethodPost, resetPath, readFunc(func(p []byte) (int, error) {
		if newSession.AccessToken == "" {
			// Reading the body starts after the middleware authenticates the reset request.
			logout := authRequest(router, http.MethodPost, logoutPath, signup.AccessToken, "")
			wantStatus(t, logout, http.StatusOK)
			newSession = readSession(t, authRequest(router, http.MethodPost, loginPath, "", credentials), http.StatusOK)
		}
		return body.Read(p)
	}))
	r.Header.Set("Authorization", "Bearer "+signup.AccessToken)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, r)
	wantStatus(t, w, http.StatusUnauthorized)
	wantStatus(t, authRequest(router, http.MethodGet, bucketsPath, newSession.AccessToken, ""), http.StatusOK)
	wantStatus(t, refreshRequest(router, newSession.RefreshCookie.Value), http.StatusOK)
	wantStatus(t, authRequest(router, http.MethodPost, loginPath, "", credentials), http.StatusOK)
}

type readFunc func([]byte) (int, error)

func (f readFunc) Read(p []byte) (int, error) { return f(p) }

func TestRefreshCookieJar(t *testing.T) {
	router, _ := newAuthTestRouter(t)
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	// The application also runs on plain HTTP on localhost for development.
	refreshURL := &url.URL{Scheme: "http", Host: "localhost:8080", Path: refreshPath}
	signupURL := &url.URL{Scheme: refreshURL.Scheme, Host: refreshURL.Host, Path: signupPath}
	logoutURL := &url.URL{Scheme: refreshURL.Scheme, Host: refreshURL.Host, Path: logoutPath}
	w := authRequest(router, http.MethodPost, signupPath, "", credentials)
	signup := readSession(t, w, http.StatusCreated)
	jar.SetCookies(signupURL, w.Result().Cookies())
	if cookies := jar.Cookies(logoutURL); len(cookies) != 0 {
		t.Fatal("refresh cookie must only be sent to the refresh path")
	}
	r := httptest.NewRequest(http.MethodPost, refreshURL.String(), nil)
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	for _, cookie := range jar.Cookies(refreshURL) {
		r.AddCookie(cookie)
	}
	w = httptest.NewRecorder()
	router.ServeHTTP(w, r)
	rotated := readSession(t, w, http.StatusOK)
	jar.SetCookies(refreshURL, w.Result().Cookies())
	if cookies := jar.Cookies(refreshURL); len(cookies) != 1 || cookies[0].Value != rotated.RefreshCookie.Value ||
		cookies[0].Value == signup.RefreshCookie.Value {
		t.Fatal("cookie jar must replace the original refresh cookie")
	}
	w = authRequest(router, http.MethodPost, logoutPath, rotated.AccessToken, "")
	wantStatus(t, w, http.StatusOK)
	jar.SetCookies(logoutURL, w.Result().Cookies())
	if cookies := jar.Cookies(refreshURL); len(cookies) != 0 {
		t.Fatal("logout must remove the refresh cookie from the cookie jar")
	}
}

func TestCrossOriginSessionRequests(t *testing.T) {
	router, _ := newAuthTestRouter(t)
	signup := readSession(t, authRequest(router, http.MethodPost, signupPath, "", credentials), http.StatusCreated)
	for _, path := range []string{signupPath, loginPath, refreshPath} {
		r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(credentials))
		r.Header.Set("Sec-Fetch-Site", "cross-site")
		r.AddCookie(signup.RefreshCookie)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		wantStatus(t, w, http.StatusForbidden)
		if w.Header().Get("Set-Cookie") != "" {
			t.Fatalf("cross-origin request to %s must leave the cookie intact", path)
		}
	}
	wantStatus(t, refreshRequest(router, signup.RefreshCookie.Value), http.StatusOK)
}

func authRequest(router http.Handler, method, path, accessToken, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if accessToken != "" {
		r.Header.Set("Authorization", "Bearer "+accessToken)
	}
	router.ServeHTTP(w, r)
	return w
}

func refreshRequest(router http.Handler, token string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, refreshPath, nil)
	if token != "" {
		r.AddCookie(&http.Cookie{Name: refreshCookieName, Value: token})
	}
	router.ServeHTTP(w, r)
	return w
}

func wantClearedRefreshCookie(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	cookie := readRefreshCookie(t, w)
	if cookie.MaxAge >= 0 || cookie.Value != "" {
		t.Fatal("response must delete the refresh cookie")
	}
}

func wantStatus(t *testing.T, w *httptest.ResponseRecorder, status int) {
	t.Helper()
	if w.Code != status {
		t.Fatalf("got %d, want %d: %s", w.Code, status, w.Body)
	}
}

func wantSuccessMessage(t *testing.T, w *httptest.ResponseRecorder, message string) {
	t.Helper()
	wantStatus(t, w, http.StatusOK)
	var body struct {
		Data struct {
			Message string `json:"message"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Data.Message != message {
		t.Errorf("message = %q, want %q", body.Data.Message, message)
	}
}

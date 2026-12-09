package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestRequireValidBearerToken(t *testing.T) {
	const secret = "jwt-tests-only-signing-secret-key"
	tokens, err := NewJWT(secret)
	if err != nil {
		t.Fatal(err)
	}
	valid, err := tokens.Issue(42)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Issuer:    tokenIssuer,
		Subject:   "42",
		IssuedAt:  jwt.NewNumericDate(now.Add(-2 * time.Hour)),
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
	}
	sign := func(method jwt.SigningMethod, key string, claims jwt.RegisteredClaims) string {
		t.Helper()
		token, err := jwt.NewWithClaims(method, claims).SignedString([]byte(key))
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	expired := claims
	expired.ExpiresAt = jwt.NewNumericDate(now.Add(-time.Hour))
	noExpiration := claims
	noExpiration.ExpiresAt = nil
	noIssuedAt := claims
	noIssuedAt.IssuedAt = nil
	noSubject := claims
	noSubject.Subject = ""
	wrongIssuer := claims
	wrongIssuer.Issuer = "different-service"
	for _, test := range []struct {
		name    string
		headers []string
		wantID  uint
	}{
		{"valid", []string{"bearer " + valid}, 42},
		{"legacy access token", []string{"Bearer " + sign(jwt.SigningMethodHS256, secret, claims)}, 42},
		{"missing header", nil, 0},
		{"multiple headers", []string{"Bearer " + valid, "Bearer " + valid}, 0},
		{"wrong scheme", []string{"Basic " + valid}, 0},
		{"malformed token", []string{"Bearer not-a-token"}, 0},
		{"wrong signing key", []string{"Bearer " + sign(jwt.SigningMethodHS256, secret+"-other", claims)}, 0},
		{"wrong algorithm", []string{"Bearer " + sign(jwt.SigningMethodHS384, secret+"-longer-key-for-sha384", claims)}, 0},
		{"wrong issuer", []string{"Bearer " + sign(jwt.SigningMethodHS256, secret, wrongIssuer)}, 0},
		{"expired", []string{"Bearer " + sign(jwt.SigningMethodHS256, secret, expired)}, 0},
		{"missing expiration", []string{"Bearer " + sign(jwt.SigningMethodHS256, secret, noExpiration)}, 0},
		{"missing issue time", []string{"Bearer " + sign(jwt.SigningMethodHS256, secret, noIssuedAt)}, 0},
		{"missing subject", []string{"Bearer " + sign(jwt.SigningMethodHS256, secret, noSubject)}, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			var userID uint
			handler := tokens.Require(func(w http.ResponseWriter, r *http.Request) {
				userID = UserID(r.Context())
				w.WriteHeader(http.StatusNoContent)
			}, func(_ context.Context, id uint) (*Principal, error) {
				return &Principal{ID: id}, nil
			})
			r := httptest.NewRequest(http.MethodPost, "/", nil)
			for _, value := range test.headers {
				r.Header.Add("Authorization", value)
			}
			w := httptest.NewRecorder()
			handler(w, r)
			if userID != test.wantID {
				t.Fatalf("user ID = %d, want %d", userID, test.wantID)
			}
			if test.wantID == 0 && (w.Code != http.StatusUnauthorized || w.Header().Get("WWW-Authenticate") != "Bearer") {
				t.Fatalf("got %d with headers %v, want 401 and a Bearer challenge", w.Code, w.Header())
			}
			if test.wantID == 0 {
				const want = `{"error":{"code":"UNAUTHORIZED","message":"Sign in to continue."}}`
				if got := w.Body.String(); got != want {
					t.Errorf("body = %q, want %q", got, want)
				}
			}
			if test.wantID != 0 && w.Code != http.StatusNoContent {
				t.Fatalf("got %d, want 204", w.Code)
			}
		})
	}
}

func TestAccessTokenLogoutCutoffWithinSameSecond(t *testing.T) {
	tokens, err := NewJWT("jwt-tests-only-signing-secret-key")
	if err != nil {
		t.Fatal(err)
	}
	second := time.Now().Add(-time.Second).Truncate(time.Second)
	cutoff := second.Add(500 * time.Millisecond)
	for _, test := range []struct {
		issuedAt time.Time
		allowed  bool
	}{
		{cutoff.Add(-time.Nanosecond), false},
		{cutoff, false},
		{cutoff.Add(time.Nanosecond), true},
	} {
		claims := accessTokenClaims{RegisteredClaims: jwt.RegisteredClaims{
			Issuer: tokenIssuer, Subject: "42", IssuedAt: jwt.NewNumericDate(test.issuedAt),
			ExpiresAt: jwt.NewNumericDate(second.Add(time.Hour)),
		}, IssuedAtNS: test.issuedAt.UnixNano()}
		raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(tokens.signingKey)
		if err != nil {
			t.Fatal(err)
		}
		access, ok := tokens.verify(raw)
		if !ok || access.validAfter(&cutoff) != test.allowed {
			t.Errorf("token issued at %s with cutoff %s: verified = %t, allowed = %t", test.issuedAt, cutoff, ok, access.validAfter(&cutoff))
		}
	}
}

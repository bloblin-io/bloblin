package auth

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"object-storage/internal/response"

	"github.com/golang-jwt/jwt/v5"
)

const (
	tokenIssuer   = "bloblin"
	tokenLifetime = time.Hour
)

type JWT struct {
	signingKey []byte
}

func NewJWT(secret string) (*JWT, error) {
	if len(strings.TrimSpace(secret)) < 32 {
		return nil, errors.New("JWT_SECRET must be at least 32 bytes")
	}
	return &JWT{signingKey: []byte(secret)}, nil
}

func (j *JWT) Issue(userID uint) (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Issuer:    tokenIssuer,
		Subject:   strconv.FormatUint(uint64(userID), 10),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(tokenLifetime)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(j.signingKey)
}

type userIDKey struct{}

// UserID returns the ID set by Require, or zero when no ID is set.
func UserID(ctx context.Context) uint {
	id, _ := ctx.Value(userIDKey{}).(uint)
	return id
}

func (j *JWT) Require(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		headers := r.Header.Values("Authorization")
		if len(headers) == 1 {
			parts := strings.Fields(headers[0])
			if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
				if id := j.verify(parts[1]); id != 0 {
					ctx := context.WithValue(r.Context(), userIDKey{}, id)
					next(w, r.WithContext(ctx))
					return
				}
			}
		}

		w.Header().Set("WWW-Authenticate", "Bearer")
		response.Error(w, http.StatusUnauthorized, response.CodeUnauthorized, "A valid bearer token is required")
	}
}

func (j *JWT) verify(raw string) uint {
	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(raw, &claims, func(*jwt.Token) (any, error) {
		return j.signingKey, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(tokenIssuer), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if err != nil {
		return 0
	}
	// SQLite IDs must fit in a signed 64-bit integer.
	id, err := strconv.ParseUint(claims.Subject, 10, 63)
	if err != nil || uint64(uint(id)) != id {
		return 0
	}
	return uint(id)
}

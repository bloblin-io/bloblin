package auth

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/bloblin-io/bloblin/internal/response"

	"github.com/golang-jwt/jwt/v5"
)

const (
	tokenIssuer   = "bloblin"
	tokenLifetime = time.Hour
)

type JWT struct {
	signingKey []byte
}

type accessTokenClaims struct {
	jwt.RegisteredClaims
	// The standard iat has second precision. Use nanoseconds for logout checks.
	IssuedAtNS int64 `json:"iat_ns,omitempty"`
}

type accessClaims struct {
	userID   uint
	issuedAt time.Time
}

func (claims accessClaims) validAfter(lastLogoutAt *time.Time) bool {
	return lastLogoutAt == nil || claims.issuedAt.After(*lastLogoutAt)
}

// Principal identifies the authenticated account and its logout timestamp at authentication.
type Principal struct {
	ID           uint
	LastLogoutAt *time.Time
}

func NewJWT(secret string) (*JWT, error) {
	if len(strings.TrimSpace(secret)) < 32 {
		return nil, response.ErrInvalidJWTSecret
	}
	return &JWT{signingKey: []byte(secret)}, nil
}

func (j *JWT) Issue(userID uint) (string, error) {
	now := time.Now()
	claims := accessTokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    tokenIssuer,
			Subject:   strconv.FormatUint(uint64(userID), 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(tokenLifetime)),
		},
		IssuedAtNS: now.UnixNano(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(j.signingKey)
}

type principalKey struct{}

// PrincipalFromContext returns the account set by Require, or a zero value if none was set.
func PrincipalFromContext(ctx context.Context) Principal {
	principal, _ := ctx.Value(principalKey{}).(Principal)
	return principal
}

// UserID returns the ID set by Require, or zero when no ID is set.
func UserID(ctx context.Context) uint {
	return PrincipalFromContext(ctx).ID
}

func (j *JWT) Require(next http.HandlerFunc, findPrincipal func(context.Context, uint) (*Principal, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if claims, ok := j.verify(bearerToken(r.Header.Values("Authorization"))); ok {
			principal, err := findPrincipal(r.Context(), claims.userID)
			if err != nil {
				response.Error(w, http.StatusInternalServerError, response.CodeInternalError, response.MessageInternalError)
				return
			}
			if principal != nil && claims.validAfter(principal.LastLogoutAt) {
				ctx := context.WithValue(r.Context(), principalKey{}, *principal)
				next(w, r.WithContext(ctx))
				return
			}
		}

		w.Header().Set("WWW-Authenticate", "Bearer")
		response.Error(w, http.StatusUnauthorized, response.CodeUnauthorized, response.MessageSignInRequired)
	}
}

func bearerToken(headers []string) string {
	if len(headers) == 1 {
		parts := strings.Fields(headers[0])
		if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
			return parts[1]
		}
	}
	return ""
}

func (j *JWT) verify(raw string) (accessClaims, bool) {
	if raw == "" {
		return accessClaims{}, false
	}
	var claims accessTokenClaims
	_, err := jwt.ParseWithClaims(raw, &claims, func(*jwt.Token) (any, error) {
		return j.signingKey, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(tokenIssuer), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if err != nil || claims.IssuedAt == nil {
		return accessClaims{}, false
	}
	// SQLite IDs must fit in a signed 64-bit integer.
	id, err := strconv.ParseUint(claims.Subject, 10, 63)
	if err != nil || id == 0 || uint64(uint(id)) != id {
		return accessClaims{}, false
	}
	issuedAt := claims.IssuedAt.Time
	if claims.IssuedAtNS != 0 {
		issuedAt = time.Unix(0, claims.IssuedAtNS)
		if issuedAt.Unix() != claims.IssuedAt.Unix() || issuedAt.After(time.Now()) {
			return accessClaims{}, false
		}
	}
	return accessClaims{userID: uint(id), issuedAt: issuedAt}, true
}

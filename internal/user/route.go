package user

import (
	"net/http"

	"github.com/bloblin-io/bloblin/internal/auth"
	"github.com/bloblin-io/bloblin/internal/response"

	"gorm.io/gorm"
)

func RequireAccess(db *gorm.DB, tokens *auth.JWT) func(http.HandlerFunc) http.HandlerFunc {
	repo := &repository{db: db}
	return func(next http.HandlerFunc) http.HandlerFunc {
		return tokens.Require(next, repo.findPrincipal)
	}
}

func RegisterRoutes(mux *http.ServeMux, db *gorm.DB, tokens *auth.JWT, requireAccess func(http.HandlerFunc) http.HandlerFunc) {
	repo := &repository{db: db}
	svc := &service{repository: repo, tokens: tokens}
	h := &handler{service: svc}

	protect := http.NewCrossOriginProtection()
	protect.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		response.Error(w, http.StatusForbidden, response.CodeForbidden, response.MessageCrossOriginAuth)
	}))
	mux.Handle("POST /v1/auth/signup", protect.Handler(http.HandlerFunc(h.signup)))
	mux.Handle("POST /v1/auth/login", protect.Handler(http.HandlerFunc(h.login)))
	mux.Handle("POST "+refreshPath, protect.Handler(http.HandlerFunc(h.refresh)))
	mux.HandleFunc("POST /v1/auth/logout", requireAccess(h.logout))
	mux.HandleFunc("POST /v1/auth/reset-password", requireAccess(h.resetPassword))
}

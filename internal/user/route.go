package user

import (
	"net/http"

	"github.com/bloblin-io/bloblin/internal/auth"

	"gorm.io/gorm"
)

func RegisterRoutes(mux *http.ServeMux, db *gorm.DB, tokens *auth.JWT) {
	repo := &repository{db: db}
	svc := &service{repository: repo}
	h := &handler{service: svc, tokens: tokens}

	mux.HandleFunc("POST /v1/auth/signup", h.signup)
	mux.HandleFunc("POST /v1/auth/login", h.login)
}

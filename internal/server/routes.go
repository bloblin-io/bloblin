package server

import (
	"net/http"

	"object-storage/internal/auth"
	"object-storage/internal/bucket"
	"object-storage/internal/user"

	"gorm.io/gorm"
)

func NewRouter(db *gorm.DB, tokens *auth.JWT) http.Handler {
	mux := http.NewServeMux()
	user.RegisterRoutes(mux, db, tokens)
	bucket.RegisterRoutes(mux, db, tokens)

	return withJSONRouteErrors(mux)
}

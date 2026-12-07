package server

import (
	"net/http"

	"object-storage/internal/bucket"

	"gorm.io/gorm"
)

func NewRouter(db *gorm.DB) http.Handler {
	mux := http.NewServeMux()
	bucket.RegisterRoutes(mux, db)

	return withJSONRouteErrors(mux)
}

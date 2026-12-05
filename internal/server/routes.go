package server

import (
	"net/http"
	"object-storage/internal/bucket"

	"gorm.io/gorm"
)

func NewRouter(db *gorm.DB) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/v1/buckets", bucket.Routes(db))
	mux.Handle("/v1/buckets/", bucket.Routes(db))

	return mux
}

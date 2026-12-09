package bucket

import (
	"net/http"

	"gorm.io/gorm"
)

func RegisterRoutes(mux *http.ServeMux, db *gorm.DB, requireAccess func(http.HandlerFunc) http.HandlerFunc) {
	repository := &BucketRepository{db: db}
	service := &BucketService{repository: repository}
	handler := &Handler{service: service}

	create := requireAccess(handler.createBucketHandler)
	mux.HandleFunc("POST /v1/buckets", create)
	mux.HandleFunc("POST /v1/buckets/{$}", create)
	mux.HandleFunc("GET /v1/buckets/{id}", requireAccess(handler.findOneBucketHandler))
	mux.HandleFunc("GET /v1/buckets", requireAccess(handler.findAllBucketsHandler))
	mux.HandleFunc("PATCH /v1/buckets/{id}", requireAccess(handler.updateBucketHandler))
	mux.HandleFunc("DELETE /v1/buckets/{id}", requireAccess(handler.deleteBucketHandler))
}

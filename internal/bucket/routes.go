package bucket

import (
	"net/http"

	"gorm.io/gorm"
)

func RegisterRoutes(mux *http.ServeMux, db *gorm.DB) {
	repository := &BucketRepository{db: db}
	service := &BucketService{repository: repository}
	handler := &Handler{service: service}

	mux.HandleFunc("POST /v1/buckets", handler.createBucketHandler)
	mux.HandleFunc("POST /v1/buckets/{$}", handler.createBucketHandler)
	mux.HandleFunc("GET /v1/buckets/{id}", handler.findOneBucketHandler)
	mux.HandleFunc("PATCH /v1/buckets/{id}", handler.updateBucketHandler)
	mux.HandleFunc("DELETE /v1/buckets/{id}", handler.deleteBucketHandler)
}

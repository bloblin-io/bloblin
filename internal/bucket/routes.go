package bucket

import (
	"net/http"

	"github.com/bloblin-io/bloblin/internal/auth"

	"gorm.io/gorm"
)

func RegisterRoutes(mux *http.ServeMux, db *gorm.DB, tokens *auth.JWT) {
	repository := &BucketRepository{db: db}
	service := &BucketService{repository: repository}
	handler := &Handler{service: service}

	create := tokens.Require(handler.createBucketHandler)
	mux.HandleFunc("POST /v1/buckets", create)
	mux.HandleFunc("POST /v1/buckets/{$}", create)
	mux.HandleFunc("GET /v1/buckets/{id}", tokens.Require(handler.findOneBucketHandler))
	mux.HandleFunc("GET /v1/buckets", tokens.Require(handler.findAllBucketsHandler))
	mux.HandleFunc("PATCH /v1/buckets/{id}", tokens.Require(handler.updateBucketHandler))
	mux.HandleFunc("DELETE /v1/buckets/{id}", tokens.Require(handler.deleteBucketHandler))
}

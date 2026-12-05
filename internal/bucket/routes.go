package bucket

import (
	"net/http"

	"gorm.io/gorm"
)

func Routes(db *gorm.DB) http.Handler {
	repository := &BucketRepository{db: db}
	service := &BucketService{repository: repository}
	handler := &Handler{service: service}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /", handler.createBucketHandler)
	return mux
}

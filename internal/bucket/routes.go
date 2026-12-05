package bucket

import (
	"net/http"

	"gorm.io/gorm"
)

func Routes(db *gorm.DB) http.Handler {
	mux := http.NewServeMux()
	handler := &Handler{
		repository: BucketRepository{
			db: db,
		},
	}
	mux.HandleFunc("POST /", handler.createBucketHandler)
	return mux
}

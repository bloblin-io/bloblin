package bucket

import (
	"net/http"

	"gorm.io/gorm"
)

func routes(db *gorm.DB) http.Handler {
	mux := http.NewServeMux()

	return mux
}

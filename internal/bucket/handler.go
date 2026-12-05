package bucket

import (
	"net/http"

	"gorm.io/gorm"
)

type Handler struct {
	db *gorm.DB
}

func (h *Handler) createBucketHandler(w http.ResponseWriter, r *http.Request) {
	
}

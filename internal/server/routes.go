package server

import (
	"net/http"

	"gorm.io/gorm"
)

func NewRouter(db *gorm.DB) http.Handler{
	mux := http.NewServeMux()
	
	return mux
}
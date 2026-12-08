package server

import (
	"net/http"

	"github.com/bloblin-io/bloblin/internal/auth"
	"github.com/bloblin-io/bloblin/internal/bucket"
	"github.com/bloblin-io/bloblin/internal/user"

	"gorm.io/gorm"
)

func NewRouter(db *gorm.DB, tokens *auth.JWT) http.Handler {
	mux := http.NewServeMux()
	user.RegisterRoutes(mux, db, tokens)
	bucket.RegisterRoutes(mux, db, tokens)

	return withJSONRouteErrors(mux)
}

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
	requireAccess := user.RequireAccess(db, tokens)
	user.RegisterRoutes(mux, db, tokens, requireAccess)
	bucket.RegisterRoutes(mux, db, requireAccess)

	return withJSONRouteErrors(mux)
}

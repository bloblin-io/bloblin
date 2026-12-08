package user

import (
	"errors"
	"net/http"

	"github.com/bloblin-io/bloblin/internal/auth"
	"github.com/bloblin-io/bloblin/internal/request"
	"github.com/bloblin-io/bloblin/internal/response"
	"github.com/bloblin-io/bloblin/internal/validation"
)

const maxCredentialsBytes = 8 * 1024

type handler struct {
	service *service
	tokens  *auth.JWT
}

func (h *handler) signup(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxCredentialsBytes)
	body := request.ReadJSON[signupDTO](w, r, response.MessageInvalidSignupDetails)
	if body == nil {
		return
	}
	account, err := h.service.signup(r.Context(), *body)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	h.writeSession(w, http.StatusCreated, account)
}

func (h *handler) login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxCredentialsBytes)
	body := request.ReadJSON[loginDTO](w, r, response.MessageInvalidLoginDetails)
	if body == nil {
		return
	}
	account, err := h.service.login(r.Context(), *body)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	h.writeSession(w, http.StatusOK, account)
}

func (h *handler) writeSession(w http.ResponseWriter, status int, account *User) {
	token, err := h.tokens.Issue(account.ID)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	response.Success(w, status, sessionResponse{User: account, AccessToken: token})
}

func writeAuthError(w http.ResponseWriter, err error) {
	var validationError *validation.Error
	switch {
	case errors.As(err, &validationError):
		response.Error(w, http.StatusBadRequest, response.CodeValidationError, validationError.Error())
	case errors.Is(err, response.ErrUsernameUnavailable):
		response.Error(w, http.StatusConflict, response.CodeConflict, response.MessageUsernameUnavailable)
	case errors.Is(err, response.ErrInvalidCredentials):
		response.Error(w, http.StatusUnauthorized, response.CodeUnauthorized, response.MessageInvalidCredentials)
	default:
		response.Error(w, http.StatusInternalServerError, response.CodeInternalError, response.MessageInternalError)
	}
}

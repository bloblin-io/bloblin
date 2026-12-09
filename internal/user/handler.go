package user

import (
	"errors"
	"net/http"
	"time"

	"github.com/bloblin-io/bloblin/internal/auth"
	"github.com/bloblin-io/bloblin/internal/request"
	"github.com/bloblin-io/bloblin/internal/response"
	"github.com/bloblin-io/bloblin/internal/validation"
)

const (
	maxCredentialsBytes = 8 * 1024
	refreshCookieName   = "refresh_token"
	refreshPath         = "/v1/auth/refresh"
)

type handler struct {
	service *service
}

func (h *handler) signup(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxCredentialsBytes)
	body := request.ReadJSON[signupDTO](w, r, response.MessageInvalidSignupDetails)
	if body == nil {
		return
	}
	session, err := h.service.signup(r.Context(), *body)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	writeSession(w, http.StatusCreated, session)
}

func (h *handler) login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxCredentialsBytes)
	body := request.ReadJSON[loginDTO](w, r, response.MessageInvalidLoginDetails)
	if body == nil {
		return
	}
	session, err := h.service.login(r.Context(), *body)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	writeSession(w, http.StatusOK, session)
}

func (h *handler) refresh(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	cookies := r.CookiesNamed(refreshCookieName)
	if len(cookies) != 1 || cookies[0].Value == "" {
		writeAuthError(w, response.ErrInvalidRefreshToken)
		return
	}
	session, err := h.service.refresh(r.Context(), cookies[0].Value)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	writeSession(w, http.StatusOK, session)
}

func (h *handler) logout(w http.ResponseWriter, r *http.Request) {
	if err := h.service.logout(r.Context(), auth.PrincipalFromContext(r.Context())); err != nil {
		writeAuthError(w, err)
		return
	}
	setRefreshCookie(w, "", time.Time{})
	response.Success(w, http.StatusOK, messageResponse{Message: "You have been signed out of all sessions."})
}

func (h *handler) resetPassword(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxCredentialsBytes)
	body := request.ReadJSON[resetPasswordDTO](w, r, response.MessageInvalidResetDetails)
	if body == nil {
		return
	}
	if err := h.service.resetPassword(r.Context(), auth.PrincipalFromContext(r.Context()), *body); err != nil {
		writeAuthError(w, err)
		return
	}
	setRefreshCookie(w, "", time.Time{})
	response.Success(w, http.StatusOK, messageResponse{Message: "Your password has been reset. Sign in again to continue."})
}

func writeSession(w http.ResponseWriter, status int, session *session) {
	w.Header().Set("Cache-Control", "no-store")
	setRefreshCookie(w, session.refreshToken, session.refreshExpiresAt)
	response.Success(w, status, sessionResponse{User: session.user, AccessToken: session.accessToken})
}

func setRefreshCookie(w http.ResponseWriter, value string, expiresAt time.Time) {
	cookie := http.Cookie{
		Name:     refreshCookieName,
		Value:    value,
		Path:     refreshPath,
		Expires:  expiresAt,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	}
	if value == "" {
		cookie.Expires = time.Unix(0, 0)
		cookie.MaxAge = -1
	}
	http.SetCookie(w, &cookie)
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
	case errors.Is(err, response.ErrInvalidRefreshToken):
		response.Error(w, http.StatusUnauthorized, response.CodeUnauthorized, response.MessageInvalidRefreshToken)
	case errors.Is(err, response.ErrSessionRevoked):
		w.Header().Set("WWW-Authenticate", "Bearer")
		response.Error(w, http.StatusUnauthorized, response.CodeUnauthorized, response.MessageSignInRequired)
	case errors.Is(err, response.ErrWrongCurrentPassword):
		response.Error(w, http.StatusUnauthorized, response.CodeUnauthorized, response.MessageWrongCurrentPassword)
	default:
		response.Error(w, http.StatusInternalServerError, response.CodeInternalError, response.MessageInternalError)
	}
}

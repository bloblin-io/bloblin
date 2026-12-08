package bucket

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/bloblin-io/bloblin/internal/auth"
	"github.com/bloblin-io/bloblin/internal/request"
	"github.com/bloblin-io/bloblin/internal/response"
	"github.com/bloblin-io/bloblin/internal/validation"
)

type Handler struct {
	service *BucketService
}

func (h *Handler) createBucketHandler(w http.ResponseWriter, r *http.Request) {
	body := request.ReadJSON[bucketNameDTO](w, r, response.MessageInvalidBucketDetails)
	if body == nil {
		return
	}

	bucket, err := h.service.create(r.Context(), auth.UserID(r.Context()), *body)
	if err != nil {
		writeBucketError(w, err)
		return
	}
	response.Success(w, http.StatusCreated, bucket)
}

func (h *Handler) findOneBucketHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := request.ReadID(w, r, "id", response.MessageInvalidBucketID)
	if !ok {
		return
	}

	bucket, err := h.service.findOne(r.Context(), id, auth.UserID(r.Context()))
	if err != nil {
		writeBucketError(w, err)
		return
	}
	response.Success(w, http.StatusOK, bucket)
}

func (h *Handler) updateBucketHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := request.ReadID(w, r, "id", response.MessageInvalidBucketID)
	if !ok {
		return
	}
	body := request.ReadJSON[bucketNameDTO](w, r, response.MessageInvalidBucketDetails)
	if body == nil {
		return
	}

	bucket, err := h.service.update(r.Context(), id, auth.UserID(r.Context()), *body)
	if err != nil {
		writeBucketError(w, err)
		return
	}
	response.Success(w, http.StatusOK, bucket)
}

func (h *Handler) deleteBucketHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := request.ReadID(w, r, "id", response.MessageInvalidBucketID)
	if !ok {
		return
	}
	if err := h.service.delete(r.Context(), id, auth.UserID(r.Context())); err != nil {
		writeBucketError(w, err)
		return
	}
	response.Success(w, http.StatusOK, struct {
		ID uint64 `json:"id"`
	}{ID: id})
}

func (h *Handler) findAllBucketsHandler(w http.ResponseWriter, r *http.Request) {
	query := request.ReadQuery[findAllBucketQueryDTO](w, r, response.MessageInvalidBucketQuery)
	fmt.Println(query)
	if query == nil {
		return
	}
	if err := h.service.findAll(r.Context(), *query); err != nil {
		writeBucketError(w, err)
	}
}

func writeBucketError(w http.ResponseWriter, err error) {
	var validationError *validation.Error
	switch {
	case errors.As(err, &validationError):
		response.Error(w, http.StatusBadRequest, response.CodeValidationError, validationError.Error())
	case errors.Is(err, response.ErrBucketNotFound):
		response.Error(w, http.StatusNotFound, response.CodeNotFound, response.MessageBucketNotFound)
	case errors.Is(err, response.ErrBucketOwnerNotFound):
		response.Error(w, http.StatusNotFound, response.CodeNotFound, response.MessageBucketOwnerNotFound)
	case errors.Is(err, response.ErrBucketNameUnavailable):
		response.Error(w, http.StatusConflict, response.CodeConflict, response.MessageBucketNameUnavailable)
	default:
		response.Error(w, http.StatusInternalServerError, response.CodeInternalError, response.MessageInternalError)
	}
}

package bucket

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"object-storage/internal/response"
	"object-storage/internal/validation"
)

type Handler struct {
	service *BucketService
}

func (h *Handler) createBucketHandler(w http.ResponseWriter, r *http.Request) {
	var body *CreateBucketDTO
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&body); err != nil || body == nil {
		response.Error(w, http.StatusBadRequest, response.CodeInvalidJSON, "Invalid bucket JSON")
		return
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		response.Error(w, http.StatusBadRequest, response.CodeInvalidJSON, "Request body must contain a single JSON object")
		return
	}

	bucket, err := h.service.create(r.Context(), *body)
	var validationError *validation.Error
	switch {
	case errors.As(err, &validationError):
		response.Error(w, http.StatusBadRequest, response.CodeValidationError, "bucket "+validationError.Error())
	case errors.Is(err, errBucketNameUnavailable):
		response.Error(w, http.StatusConflict, response.CodeConflict, "Bucket with the same name already exists")
	case err != nil:
		response.Error(w, http.StatusInternalServerError, response.CodeInternalError, http.StatusText(http.StatusInternalServerError))
	default:
		response.Success(w, http.StatusCreated, bucket)
	}
}

func (h *Handler) findOneBucketHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 63)
	if err != nil || id == 0 {
		response.Error(w, http.StatusBadRequest, response.CodeValidationError, "Bucket id should be a valid positive number.")
		return
	}

	bucket, err := h.service.findOne(r.Context(), id)
	switch {
	case errors.Is(err, errBucketNotFound):
		response.Error(w, http.StatusNotFound, response.CodeNotFound, "Bucket Not Found.")
	case err != nil:
		response.Error(w, http.StatusInternalServerError, response.CodeInternalError, http.StatusText(http.StatusInternalServerError))
	default:
		response.Success(w, http.StatusOK, bucket)
	}
}

package bucket

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"object-storage/internal/validation"
)

type Handler struct {
	service *BucketService
}

func (h *Handler) createBucketHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var body *CreateBucketDTO
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&body); err != nil || body == nil {
		writeBucketError(w, http.StatusBadRequest, "Invalid bucket JSON")
		return
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		writeBucketError(w, http.StatusBadRequest, "Request body must contain a single JSON object")
		return
	}

	bucket, err := h.service.create(*body)
	var validationError *validation.Error
	switch {
	case errors.As(err, &validationError):
		writeBucketError(w, http.StatusBadRequest, "bucket "+validationError.Error())
	case errors.Is(err, errBucketNameUnavailable):
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "Failed",
			"Message": "Bucket with the same name already exists",
		})
	case err != nil:
		writeBucketError(w, http.StatusInternalServerError, "Internal Server Error")
	default:
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(bucket)
	}
}

func writeBucketError(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "Failed",
		"message": message,
	})
}

package bucket

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"gorm.io/gorm"
)

type Handler struct {
	repository BucketRepository
}

func (h *Handler) createBucketHandler(w http.ResponseWriter, r *http.Request) {
	var body CreateBucketDTO

	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		log.Fatal("Invalid Json")
	}
	if len(body.Name) == 0 {
		log.Fatal("Bucket name is required.")
	}
	_, err = h.repository.FindByName(body.Name)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		bucket := &Bucket{
			Name:     body.Name,
			IsPublic: body.IsPublic,
		}
		if err := h.repository.Create(bucket); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(500)
			response := make(map[string]string)
			response["status"] = "Failed"
			response["message"] = "Internal Server Error"
			json.NewEncoder(w).Encode(response)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(bucket)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(409)
	response := make(map[string]string)
	response["status"] = "Failed"
	response["Message"] = "Bucket with the same name already exists"
	json.NewEncoder(w).Encode(response)
}

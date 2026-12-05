package validation_test

import (
	"errors"
	"testing"

	"object-storage/internal/validation"
)

func TestStructValidatesTaggedFields(t *testing.T) {
	type metadata struct {
		ContentType string `json:"contentType" validate:"required"`
	}
	type uploadInput struct {
		ObjectKey string   `json:"key,omitempty" validate:"notblank"`
		Size      int      `json:"size" validate:"min=1"`
		Metadata  metadata `json:"metadata"`
	}

	err := validation.Struct(&uploadInput{ObjectKey: " \u00a0\t"})
	var validationError *validation.Error
	if !errors.As(err, &validationError) {
		t.Fatalf("expected a validation error, got %v", err)
	}
	want := "key is required, size is invalid, metadata.contentType is required"
	if got := validationError.Error(); got != want {
		t.Errorf("validation error = %q, want %q", got, want)
	}

	valid := uploadInput{
		ObjectKey: "photo.jpg",
		Size:      10,
		Metadata:  metadata{ContentType: "image/jpeg"},
	}
	if err := validation.Struct(valid); err != nil {
		t.Fatalf("valid input was rejected: %v", err)
	}
}

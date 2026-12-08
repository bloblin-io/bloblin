package validation_test

import (
	"errors"
	"testing"

	"github.com/bloblin-io/bloblin/internal/validation"
)

func TestStructValidatesTaggedFields(t *testing.T) {
	type metadata struct {
		ContentType string `json:"contentType" validate:"required"`
	}
	type uploadInput struct {
		ObjectKey    string   `json:"key,omitempty" validate:"notblank"`
		Size         int      `json:"size" validate:"min=1"`
		ContactEmail string   `json:"contactEmail" label:"Contact email" validate:"email"`
		Metadata     metadata `json:"metadata"`
	}

	err := validation.Struct(&uploadInput{ObjectKey: " \u00a0\t"})
	var validationError *validation.Error
	if !errors.As(err, &validationError) {
		t.Fatalf("expected a validation error, got %v", err)
	}
	want := "key is required. size must be 1 or greater. Contact email must be a valid email address. metadata.contentType is required."
	if got := validationError.Error(); got != want {
		t.Errorf("validation error = %q, want %q", got, want)
	}

	valid := uploadInput{
		ObjectKey:    "photo.jpg",
		Size:         10,
		ContactEmail: "owner@example.com",
		Metadata:     metadata{ContentType: "image/jpeg"},
	}
	if err := validation.Struct(valid); err != nil {
		t.Fatalf("valid input was rejected: %v", err)
	}
}

func TestStructUsesGenericMessageWhenTranslationIsMissing(t *testing.T) {
	input := struct {
		SourceURL string `json:"sourceUrl" validate:"http_url"`
	}{SourceURL: "invalid"}

	err := validation.Struct(input)
	if err == nil || err.Error() != "sourceUrl is invalid." {
		t.Errorf("expected a generic field error, got %v", err)
	}
}

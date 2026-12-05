package bucket

import (
	"errors"

	"object-storage/internal/validation"
)

var errBucketNameUnavailable = errors.New("bucket name unavailable")

type BucketService struct {
	repository *BucketRepository
}

func (s *BucketService) create(input CreateBucketDTO) (*Bucket, error) {
	if err := validation.Struct(input); err != nil {
		return nil, err
	}

	if _, err := s.repository.FindByName(input.Name); !errors.Is(err, errBucketNotFound) {
		return nil, errBucketNameUnavailable
	}

	bucket := &Bucket{
		Name:     input.Name,
		IsPublic: input.IsPublic,
	}
	if err := s.repository.Create(bucket); err != nil {
		return nil, err
	}
	return bucket, nil
}

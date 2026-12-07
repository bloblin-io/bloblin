package bucket

import (
	"context"
	"errors"

	"object-storage/internal/validation"
)

var errBucketNameUnavailable = errors.New("bucket name unavailable")

type BucketService struct {
	repository *BucketRepository
}

func (s *BucketService) create(ctx context.Context, input CreateBucketDTO) (*Bucket, error) {
	if err := validation.Struct(input); err != nil {
		return nil, err
	}

	_, err := s.repository.FindByName(ctx, input.Name)
	switch {
	case err == nil:
		return nil, errBucketNameUnavailable
	case !errors.Is(err, errBucketNotFound):
		return nil, err
	}

	bucket := &Bucket{
		Name:     input.Name,
		IsPublic: input.IsPublic,
	}
	if err := s.repository.Create(ctx, bucket); err != nil {
		return nil, err
	}
	return bucket, nil
}

func (s *BucketService) findOne(ctx context.Context, id uint64) (*Bucket, error) {
	return s.repository.FindPublicByID(ctx, id)
}

func (s *BucketService) update(ctx context.Context, id uint64, input UpdateBucketDTO) (*Bucket, error) {
	if err := validation.Struct(input); err != nil {
		return nil, err
	}
	return s.repository.UpdatePublicByID(ctx, id, input)
}

func (s *BucketService) delete(ctx context.Context, id uint64) error {
	return s.repository.DeletePublicByID(ctx, id)
}

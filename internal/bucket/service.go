package bucket

import (
	"context"
	"errors"

	"github.com/bloblin-io/bloblin/internal/response"
	"github.com/bloblin-io/bloblin/internal/validation"
)

type BucketService struct {
	repository *BucketRepository
}

func (s *BucketService) create(ctx context.Context, userID uint, input bucketNameDTO) (*Bucket, error) {
	if err := validation.Struct(input); err != nil {
		return nil, err
	}

	_, err := s.repository.FindByName(ctx, input.Name)
	switch {
	case err == nil:
		return nil, response.ErrBucketNameUnavailable
	case !errors.Is(err, response.ErrBucketNotFound):
		return nil, err
	}

	bucket := &Bucket{
		UserID: userID,
		Name:   input.Name,
	}
	if err := s.repository.Create(ctx, bucket); err != nil {
		return nil, err
	}
	return bucket, nil
}

func (s *BucketService) findOne(ctx context.Context, id uint64, userID uint) (*bucketDetailsDTO, error) {
	return s.repository.FindOwnedByID(ctx, id, userID)
}

func (s *BucketService) update(ctx context.Context, id uint64, userID uint, input bucketNameDTO) (*Bucket, error) {
	if err := validation.Struct(input); err != nil {
		return nil, err
	}
	return s.repository.UpdateOwnedByID(ctx, id, userID, input.Name)
}

func (s *BucketService) delete(ctx context.Context, id uint64, userID uint) error {
	return s.repository.DeleteOwnedByID(ctx, id, userID)
}

func (s *BucketService) findAll(ctx context.Context, query findAllBucketQueryDTO) error {
	return validation.Struct(query)
}

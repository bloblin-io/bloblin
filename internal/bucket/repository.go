package bucket

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

var errBucketNotFound = errors.New("bucket not found")

type BucketRepository struct {
	db *gorm.DB
}

func (repository *BucketRepository) Create(ctx context.Context, bucket *Bucket) error {
	return repository.db.WithContext(ctx).Create(bucket).Error
}

func (repository *BucketRepository) FindByName(ctx context.Context, name string) (*Bucket, error) {
	var bucket Bucket

	err := repository.db.WithContext(ctx).Where("name = ?", name).First(&bucket).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errBucketNotFound
	}
	if err != nil {
		return nil, err
	}

	return &bucket, nil
}

func (repository *BucketRepository) FindPublicByID(ctx context.Context, id uint64) (*Bucket, error) {
	var bucket Bucket
	err := repository.db.WithContext(ctx).
		Where("id = ? AND is_public = ?", id, true).
		First(&bucket).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errBucketNotFound
	}
	if err != nil {
		return nil, err
	}

	return &bucket, nil
}

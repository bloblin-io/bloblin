package bucket

import (
	"errors"

	"gorm.io/gorm"
)

var errBucketNotFound = errors.New("bucket not found")

type BucketRepository struct {
	db *gorm.DB
}

func (repository *BucketRepository) Create(bucket *Bucket) error {
	return repository.db.Create(bucket).Error
}

func (repository *BucketRepository) FindByName(name string) (*Bucket, error) {
	var bucket Bucket

	err := repository.db.Where("name = ?", name).First(&bucket).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errBucketNotFound
	}
	if err != nil {
		return nil, err
	}

	return &bucket, nil
}

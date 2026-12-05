package bucket

import "gorm.io/gorm"

type BucketRepository struct {
	db *gorm.DB
}

func (repository *BucketRepository) Create(bucket *Bucket) error {
	return repository.db.Create(bucket).Error
}

func (repository *BucketRepository) FindByName(name string) (*Bucket, error) {
	var bucket Bucket

	if err := repository.db.Where("name = ?", name).First(&bucket).Error; err != nil {
		return nil, err
	}

	return &bucket, nil
}

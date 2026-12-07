package bucket

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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
	err := repository.publicByID(ctx, id).First(&bucket).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errBucketNotFound
	}
	if err != nil {
		return nil, err
	}

	return &bucket, nil
}

func (repository *BucketRepository) UpdatePublicByID(ctx context.Context, id uint64, input UpdateBucketDTO) (*Bucket, error) {
	updates := make(map[string]any, 2)
	if input.Name != nil {
		updates["name"] = *input.Name
	}
	if input.IsPublic != nil {
		updates["is_public"] = *input.IsPublic
	}

	var bucket Bucket
	result := repository.publicByID(ctx, id).Model(&bucket).
		Clauses(clause.Returning{}).Updates(updates)
	if result.Error != nil {
		err := result.Error
		if translator, ok := repository.db.Dialector.(gorm.ErrorTranslator); ok {
			err = translator.Translate(err)
		}
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, errBucketNameUnavailable
		}
		return nil, err
	}
	if result.RowsAffected == 0 {
		return nil, errBucketNotFound
	}
	return &bucket, nil
}

func (repository *BucketRepository) DeletePublicByID(ctx context.Context, id uint64) error {
	result := repository.publicByID(ctx, id).Delete(&Bucket{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errBucketNotFound
	}
	return nil
}

func (repository *BucketRepository) publicByID(ctx context.Context, id uint64) *gorm.DB {
	return repository.db.WithContext(ctx).Where("id = ? AND is_public = ?", id, true)
}

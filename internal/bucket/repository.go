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
	err := repository.translateError(repository.db.WithContext(ctx).Create(bucket).Error)
	switch {
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		return errBucketOwnerNotFound
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return errBucketNameUnavailable
	default:
		return err
	}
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

func (repository *BucketRepository) FindOwnedByID(ctx context.Context, id uint64, userID uint) (*Bucket, error) {
	var bucket Bucket
	err := repository.ownedByID(ctx, id, userID).First(&bucket).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errBucketNotFound
	}
	if err != nil {
		return nil, err
	}

	return &bucket, nil
}

func (repository *BucketRepository) UpdateOwnedByID(ctx context.Context, id uint64, userID uint, name string) (*Bucket, error) {
	var bucket Bucket
	result := repository.ownedByID(ctx, id, userID).Model(&bucket).
		Clauses(clause.Returning{}).Update("name", name)
	if result.Error != nil {
		err := repository.translateError(result.Error)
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

func (repository *BucketRepository) DeleteOwnedByID(ctx context.Context, id uint64, userID uint) error {
	result := repository.ownedByID(ctx, id, userID).Delete(&Bucket{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errBucketNotFound
	}
	return nil
}

func (repository *BucketRepository) ownedByID(ctx context.Context, id uint64, userID uint) *gorm.DB {
	return repository.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID)
}

func (repository *BucketRepository) translateError(err error) error {
	if translator, ok := repository.db.Dialector.(gorm.ErrorTranslator); ok {
		return translator.Translate(err)
	}
	return err
}

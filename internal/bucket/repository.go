package bucket

import (
	"context"
	"errors"

	"github.com/bloblin-io/bloblin/internal/response"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type BucketRepository struct {
	db *gorm.DB
}

func (repository *BucketRepository) Create(ctx context.Context, bucket *Bucket) error {
	err := repository.translateError(repository.db.WithContext(ctx).Create(bucket).Error)
	switch {
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		return response.ErrBucketOwnerNotFound
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return response.ErrBucketNameUnavailable
	default:
		return err
	}
}

func (repository *BucketRepository) FindByName(ctx context.Context, name string) (*Bucket, error) {
	var bucket Bucket

	err := repository.db.WithContext(ctx).Where("name = ?", name).First(&bucket).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, response.ErrBucketNotFound
	}
	if err != nil {
		return nil, err
	}

	return &bucket, nil
}

func (repository *BucketRepository) FindOwnedByID(ctx context.Context, id uint64, userID uint) (*bucketDetailsDTO, error) {
	var bucket bucketDetailsDTO
	err := repository.ownedByID(ctx, id, userID).Table("buckets").
		Preload("User", func(query *gorm.DB) *gorm.DB {
			return query.Select("id", "username")
		}).
		First(&bucket).Error
	if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && bucket.User == nil) {
		return nil, response.ErrBucketNotFound
	}
	if err != nil {
		return nil, err
	}

	return &bucket, nil
}

func (repository *BucketRepository) FindAllOwned(ctx context.Context, userID uint, search string, sort bucketSort, limit, offset int) ([]bucketDetailsDTO, int64, error) {
	buckets := make([]bucketDetailsDTO, 0)
	var total int64
	// The count and page rows must come from the same database snapshot.
	err := repository.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		query := tx.Table("buckets").Where("user_id = ?", userID)
		if search != "" {
			query = query.Where("name LIKE ?", search+"%")
		}
		if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
			return err
		}
		if int64(offset) >= total {
			return nil
		}

		column := clause.Column{Name: "id"}
		switch sort.field {
		case bucketSortName:
			column.Name = "name"
		case bucketSortCreatedAt:
			// Compare timestamps across the time zone offsets stored in created_at.
			column = clause.Column{Name: "JULIANDAY(created_at)", Raw: true}
		}
		query = query.Order(clause.OrderByColumn{Column: column, Desc: sort.descending})
		if column.Name != "id" {
			query = query.Order("id ASC")
		}
		return query.Limit(limit).Offset(offset).
			Preload("User", func(query *gorm.DB) *gorm.DB {
				return query.Select("id", "username")
			}).Find(&buckets).Error
	})
	if err != nil {
		return nil, 0, err
	}
	return buckets, total, nil
}

func (repository *BucketRepository) UpdateOwnedByID(ctx context.Context, id uint64, userID uint, name string) (*Bucket, error) {
	var bucket Bucket
	result := repository.ownedByID(ctx, id, userID).Model(&bucket).
		Clauses(clause.Returning{}).Update("name", name)
	if result.Error != nil {
		err := repository.translateError(result.Error)
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, response.ErrBucketNameUnavailable
		}
		return nil, err
	}
	if result.RowsAffected == 0 {
		return nil, response.ErrBucketNotFound
	}
	return &bucket, nil
}

func (repository *BucketRepository) DeleteOwnedByID(ctx context.Context, id uint64, userID uint) error {
	result := repository.ownedByID(ctx, id, userID).Delete(&Bucket{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return response.ErrBucketNotFound
	}
	return nil
}

func (repository *BucketRepository) ownedByID(ctx context.Context, id uint64, userID uint) *gorm.DB {
	return repository.db.WithContext(ctx).Where("buckets.id = ? AND buckets.user_id = ?", id, userID)
}

func (repository *BucketRepository) translateError(err error) error {
	if translator, ok := repository.db.Dialector.(gorm.ErrorTranslator); ok {
		return translator.Translate(err)
	}
	return err
}

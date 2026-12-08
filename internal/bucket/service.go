package bucket

import (
	"context"
	"errors"
	"math"
	"strings"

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

func (s *BucketService) findAll(ctx context.Context, userID uint, dto *findAllBucketQueryDTO) ([]bucketDetailsDTO, response.PaginationMeta, error) {
	if err := validation.Struct(dto); err != nil {
		return nil, response.PaginationMeta{}, err
	}
	page, limit, search := 1, 25, ""
	if dto.Page != nil {
		page = *dto.Page
	}

	if dto.Limit != nil {
		limit = *dto.Limit
	}

	if dto.Search != nil {
		search = *dto.Search
	}
	sort, err := parseBucketSort(dto.Sort)
	if err != nil {
		return nil, response.PaginationMeta{}, err
	}
	if page-1 > math.MaxInt/limit {
		return nil, response.PaginationMeta{}, response.ErrBucketPageOutOfRange
	}
	offset := (page - 1) * limit
	buckets, total, err := s.repository.FindAllOwned(ctx, userID, search, sort, limit, offset)
	if err != nil {
		return nil, response.PaginationMeta{}, err
	}

	totalPages := total / int64(limit)
	if total%int64(limit) != 0 {
		totalPages++
	}
	meta := response.PaginationMeta{
		Page:            page,
		PageSize:        limit,
		TotalPages:      totalPages,
		Total:           total,
		HasNextPage:     int64(page) < totalPages,
		HasPreviousPage: page > 1 && int64(page-1) <= totalPages,
	}
	return buckets, meta, nil
}

const (
	bucketSortID        = "id"
	bucketSortName      = "name"
	bucketSortCreatedAt = "createdAt"
)

type bucketSort struct {
	field      string
	descending bool
}

func parseBucketSort(value *string) (bucketSort, error) {
	if value == nil {
		return bucketSort{field: bucketSortID}, nil
	}
	field, direction, hasDirection := strings.Cut(*value, ":")
	switch field {
	case bucketSortID, bucketSortName, bucketSortCreatedAt:
	default:
		return bucketSort{}, response.ErrInvalidBucketSort
	}
	if hasDirection && direction != "asc" && direction != "desc" {
		return bucketSort{}, response.ErrInvalidBucketSort
	}
	return bucketSort{field: field, descending: direction == "desc"}, nil
}

package user

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var errUsernameUnavailable = errors.New("username unavailable")

type repository struct {
	db *gorm.DB
}

func (r *repository) create(ctx context.Context, account *User) error {
	result := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "username"}},
		DoNothing: true,
	}).Create(account)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errUsernameUnavailable
	}
	return nil
}

func (r *repository) findByUsername(ctx context.Context, username string) (User, error) {
	// A missing username leaves a zero-value account for the password check.
	var account User
	err := r.db.WithContext(ctx).Where("username = ?", username).Limit(1).Find(&account).Error
	return account, err
}

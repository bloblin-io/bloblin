package user

import (
	"context"
	"errors"
	"time"

	"github.com/bloblin-io/bloblin/internal/auth"
	"github.com/bloblin-io/bloblin/internal/response"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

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
		return response.ErrUsernameUnavailable
	}
	return nil
}

func (r *repository) findByUsername(ctx context.Context, username string) (User, error) {
	// A missing username leaves a zero-value account for the password check.
	var account User
	err := r.db.WithContext(ctx).Where("username = ?", username).Limit(1).Find(&account).Error
	return account, err
}

func (r *repository) findByID(ctx context.Context, id uint) (User, error) {
	var account User
	err := r.db.WithContext(ctx).Take(&account, id).Error
	return account, err
}

func (r *repository) findPasswordHash(ctx context.Context, id uint) (string, error) {
	var account User
	err := r.db.WithContext(ctx).Select("password").Take(&account, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", response.ErrSessionRevoked
	}
	return account.PasswordHash, err
}

func (r *repository) findPrincipal(ctx context.Context, id uint) (*auth.Principal, error) {
	var principal auth.Principal
	err := r.db.WithContext(ctx).Model(&User{}).Select("id", "last_logout_at").Take(&principal, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &principal, err
}

func (r *repository) transaction(ctx context.Context, run func(*repository) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return run(&repository{db: tx})
	})
}

func (r *repository) saveRefreshToken(ctx context.Context, account User, hash string, expiresAt time.Time) error {
	// Credentials are checked before this write. A logout or reset in between invalidates that check.
	result := r.db.WithContext(ctx).Exec(`
		INSERT INTO refresh_tokens (token_hash, user_id, expires_at)
		SELECT ?, id, ? FROM users WHERE id = ? AND password = ? AND last_logout_at IS ?`,
		hash, expiresAt.Unix(), account.ID, account.PasswordHash, account.LastLogoutAt)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return response.ErrSessionRevoked
	}
	return nil
}

func (r *repository) rotateRefreshToken(ctx context.Context, oldHash, newHash string) (RefreshToken, error) {
	var token RefreshToken
	// The update consumes the old credential and claims the write lock in one statement.
	result := r.db.WithContext(ctx).Model(&token).
		Where("token_hash = ? AND expires_at > unixepoch()", oldHash).
		Clauses(clause.Returning{}).Update("token_hash", newHash)
	if result.Error != nil {
		return RefreshToken{}, result.Error
	}
	if result.RowsAffected == 0 {
		return RefreshToken{}, response.ErrInvalidRefreshToken
	}
	return token, nil
}

func (r *repository) endSessions(ctx context.Context, principal auth.Principal, newPasswordHash string) error {
	return r.transaction(ctx, func(tx *repository) error {
		// Set the cutoff under the same write lock used to rotate refresh tokens.
		if err := tx.db.Where("user_id = ?", principal.ID).Delete(&RefreshToken{}).Error; err != nil {
			return err
		}
		updates := map[string]any{"last_logout_at": time.Now().UTC()}
		if newPasswordHash != "" {
			updates["password"] = newPasswordHash
		}
		// A request authenticated before another logout cannot revoke a newer session.
		result := tx.db.Model(&User{}).
			Where("id = ? AND last_logout_at IS ?", principal.ID, principal.LastLogoutAt).Updates(updates)
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return response.ErrSessionRevoked
		}
		return nil
	})
}

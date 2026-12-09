package user

import (
	"context"
	"errors"
	"time"

	"github.com/bloblin-io/bloblin/internal/auth"
	"github.com/bloblin-io/bloblin/internal/response"
	"github.com/bloblin-io/bloblin/internal/validation"

	"gorm.io/gorm"
)

type service struct {
	repository *repository
	tokens     *auth.JWT
}

type session struct {
	user             *User
	accessToken      string
	refreshToken     string
	refreshExpiresAt time.Time
}

func (s *service) signup(ctx context.Context, input signupDTO) (*session, error) {
	if err := validation.Struct(input); err != nil {
		return nil, err
	}
	account := User{Username: input.Username, PasswordHash: hashPassword(input.Password)}
	var result *session
	err := s.repository.transaction(ctx, func(repo *repository) error {
		if err := repo.create(ctx, &account); err != nil {
			return err
		}
		var err error
		result, err = s.startSession(ctx, repo, account)
		return err
	})
	return result, err
}

func (s *service) login(ctx context.Context, input loginDTO) (*session, error) {
	if err := validation.Struct(input); err != nil {
		return nil, err
	}
	account, err := s.repository.findByUsername(ctx, input.Username)
	if err != nil {
		return nil, err
	}
	if !passwordMatches(input.Password, account.PasswordHash) {
		return nil, response.ErrInvalidCredentials
	}
	return s.startSession(ctx, s.repository, account)
}

func (s *service) startSession(ctx context.Context, repo *repository, account User) (*session, error) {
	refresh := newRefreshToken()
	expiresAt := time.Now().Add(refreshTokenLifetime).Truncate(time.Second)
	result, err := s.issueSession(account, refresh, expiresAt)
	if err != nil {
		return nil, err
	}
	if err := repo.saveRefreshToken(ctx, account, refreshTokenHash(refresh), expiresAt); err != nil {
		return nil, err
	}
	return result, nil
}

func (s *service) refresh(ctx context.Context, currentRefresh string) (*session, error) {
	refresh := newRefreshToken()
	var result *session
	err := s.repository.transaction(ctx, func(repo *repository) error {
		token, err := repo.rotateRefreshToken(ctx, refreshTokenHash(currentRefresh), refreshTokenHash(refresh))
		if err != nil {
			return err
		}
		account, err := repo.findByID(ctx, token.UserID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.ErrInvalidRefreshToken
		}
		if err != nil {
			return err
		}
		result, err = s.issueSession(account, refresh, time.Unix(token.ExpiresAt, 0))
		return err
	})
	return result, err
}

func (s *service) issueSession(account User, refresh string, expiresAt time.Time) (*session, error) {
	access, err := s.tokens.Issue(account.ID)
	if err != nil {
		return nil, err
	}
	return &session{user: &account, accessToken: access, refreshToken: refresh, refreshExpiresAt: expiresAt}, nil
}

func (s *service) logout(ctx context.Context, principal auth.Principal) error {
	return s.repository.endSessions(ctx, principal, "")
}

func (s *service) resetPassword(ctx context.Context, principal auth.Principal, input resetPasswordDTO) error {
	if err := validation.Struct(input); err != nil {
		return err
	}
	passwordHash, err := s.repository.findPasswordHash(ctx, principal.ID)
	if err != nil {
		return err
	}
	if !passwordMatches(input.CurrentPassword, passwordHash) {
		return response.ErrWrongCurrentPassword
	}
	return s.repository.endSessions(ctx, principal, hashPassword(input.NewPassword))
}

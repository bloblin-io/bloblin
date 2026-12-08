package user

import (
	"context"

	"github.com/bloblin-io/bloblin/internal/response"
	"github.com/bloblin-io/bloblin/internal/validation"
)

type service struct {
	repository *repository
}

func (s *service) signup(ctx context.Context, input signupDTO) (*User, error) {
	if err := validation.Struct(input); err != nil {
		return nil, err
	}
	account := &User{Username: input.Username, PasswordHash: hashPassword(input.Password)}
	if err := s.repository.create(ctx, account); err != nil {
		return nil, err
	}
	return account, nil
}

func (s *service) login(ctx context.Context, input loginDTO) (*User, error) {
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
	return &account, nil
}

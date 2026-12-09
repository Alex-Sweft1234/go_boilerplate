package auth

import (
	"context"
	"errors"
	"fmt"

	"boilerplate/internal/modules/user"
	usermodel "boilerplate/internal/modules/user/model"
	"boilerplate/internal/platform/token"

	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy password"), bcrypt.DefaultCost)

type Service struct {
	users  *user.Service
	tokens *token.Service
}

func NewService(users *user.Service, tokens *token.Service) *Service {
	return &Service{
		users:  users,
		tokens: tokens,
	}
}

func (s *Service) Login(ctx context.Context, dto LoginDTO) (*TokenResponse, error) {
	account, err := s.users.FindByEmail(ctx, dto.Email)

	switch {
	case errors.Is(err, usermodel.ErrNotFound):
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(dto.Password))

		return nil, ErrInvalidCredentials
	case err != nil:
		return nil, fmt.Errorf("login: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(account.PasswordHash), []byte(dto.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	accessToken, expiresAt, err := s.tokens.Issue(account.ID)

	if err != nil {
		return nil, fmt.Errorf("login: %w", err)
	}

	return &TokenResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresAt:   expiresAt,
	}, nil
}

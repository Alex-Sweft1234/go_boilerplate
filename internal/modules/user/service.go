package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"boilerplate/internal/modules/user/model"
	"boilerplate/internal/modules/user/repository"
	"boilerplate/internal/platform/database"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repository *repository.Repository
}

func NewService(repo *repository.Repository) *Service {
	return &Service{
		repository: repo,
	}
}

func (s *Service) GetUser(ctx context.Context, id int64) (*model.User, error) {
	user, err := s.repository.FindByID(ctx, id)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find user by id: %w", err)
	}

	return user, nil
}

func (s *Service) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	user, err := s.repository.FindByEmail(ctx, email)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, model.ErrNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find user by email: %w", err)
	}

	return user, nil
}

func (s *Service) CreateUser(ctx context.Context, dto CreateUserDTO) (*model.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(dto.Password), bcrypt.DefaultCost)

	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &model.User{Name: dto.Name, Email: dto.Email, PasswordHash: string(hash)}

	if err := s.repository.Create(ctx, user); err != nil {
		if database.IsUniqueViolation(err) {
			return nil, model.ErrEmailTaken
		}

		return nil, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

func (s *Service) UpdateUser(ctx context.Context, id int64, dto UpdateUserDTO) (*model.User, error) {
	changes := repository.ProfileChanges{
		Name:  dto.Name,
		Email: dto.Email,
	}

	if dto.Password != nil {
		hash, err := bcrypt.GenerateFromPassword([]byte(*dto.Password), bcrypt.DefaultCost)

		if err != nil {
			return nil, fmt.Errorf("hash password: %w", err)
		}

		passwordHash := string(hash)

		changes.PasswordHash = &passwordHash
	}

	user, err := s.repository.Update(ctx, id, changes)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, model.ErrNotFound
	case database.IsUniqueViolation(err):
		return nil, model.ErrEmailTaken
	case err != nil:
		return nil, fmt.Errorf("update user: %w", err)
	}
	return user, nil
}

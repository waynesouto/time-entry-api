package user

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/shared/apperror"
	"github.com/waynesouto/time-entry-api/internal/shared/dto"
	"github.com/waynesouto/time-entry-api/internal/shared/validation"
)

type ServiceImpl struct {
	repo Repository
}

func NewService(repo Repository) *ServiceImpl {
	return &ServiceImpl{repo: repo}
}

func (s *ServiceImpl) Create(ctx context.Context, input CreateUserInput) (*User, error) {
	if err := validation.Validate.Struct(input); err != nil {
		return nil, apperror.BadRequest(err.Error())
	}

	existing, err := s.repo.FindByEmail(ctx, input.Email)
	if err == nil && existing != nil {
		return nil, apperror.Conflict("email already in use")
	}
	if err != nil && !errors.Is(err, ErrNotFound) {
		return nil, apperror.Internal("failed to check user email", err)
	}

	u := &User{
		Name:  input.Name,
		Email: input.Email,
	}
	if err := s.repo.Create(ctx, u); err != nil {
		if errors.Is(err, ErrEmailAlreadyInUse) {
			return nil, apperror.Conflict("email already in use")
		}

		return nil, apperror.Internal("failed to create user", err)
	}
	return u, nil
}

func (s *ServiceImpl) Update(ctx context.Context, id uuid.UUID, input UpdateUserInput) (*User, error) {
	if input.isEmpty() {
		return nil, apperror.BadRequest("at least one field must be provided")
	}
	if err := validation.Validate.Struct(input); err != nil {
		return nil, apperror.BadRequest(err.Error())
	}

	if _, err := s.FindByID(ctx, id); err != nil {
		return nil, err
	}

	updated, err := s.repo.Update(ctx, id, input.Fields())
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, apperror.NotFound("user not found")
		}
		return nil, apperror.Internal("failed to update user", err)
	}

	return updated, nil
}

func (s *ServiceImpl) FindByID(ctx context.Context, id uuid.UUID) (*User, error) {
	u, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, apperror.NotFound("user not found")
		}
		return nil, apperror.Internal("failed to fetch user", err)
	}
	return u, nil
}

func (s *ServiceImpl) List(ctx context.Context, input ListUsersInput) (dto.Page[User], error) {
	if err := validation.Validate.Struct(input); err != nil {
		return dto.Page[User]{}, apperror.BadRequest(err.Error())
	}

	page, err := s.repo.List(ctx, input)
	if err != nil {
		return dto.Page[User]{}, apperror.Internal("failed to list users", err)
	}

	return page, nil
}

func (s *ServiceImpl) Delete(ctx context.Context, id uuid.UUID) error {
	if _, err := s.FindByID(ctx, id); err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return apperror.Internal("error to delete user", err)
	}

	return nil
}

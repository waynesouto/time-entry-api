package user

import (
	"context"
	"errors"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/waynesouto/chronos/internal/shared/apperror"
	"gorm.io/gorm"
)

var validate = validator.New()

type ServiceImpl struct {
	repo Repository
}

func NewService(repo Repository) *ServiceImpl {
	return &ServiceImpl{repo: repo}
}

func (s *ServiceImpl) Create(ctx context.Context, input CreateUserInput) (*User, error) {
	if err := validate.Struct(input); err != nil {
		return nil, apperror.BadRequest(err.Error())
	}

	exists, _ := s.repo.FindByEmail(ctx, input.Email)
	if exists != nil {
		return nil, apperror.Conflict("email already in use")
	}

	u := &User{
		Name:  input.Name,
		Email: input.Email,
	}
	if err := s.repo.Create(ctx, u); err != nil {
		return nil, apperror.Internal("failed to create user")
	}
	return u, nil
}

func (s *ServiceImpl) Update(ctx context.Context, id uuid.UUID, input UpdateUserInput) (*User, error) {
	if input.isEmpty() {
		return nil, apperror.BadRequest("at least one field must be provided")
	}
	if err := validate.Struct(input); err != nil {
		return nil, apperror.BadRequest(err.Error())
	}

	fields := map[string]any{}
	if input.Name != nil {
		fields["name"] = *input.Name
	}

	updated, err := s.repo.Update(ctx, id, fields)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("user not found")
		}
		return nil, apperror.Internal("failed to update user")
	}

	return updated, nil

}

func (s *ServiceImpl) FindByID(ctx context.Context, id uuid.UUID) (*User, error) {
	u, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("user not found")
		}
		return nil, apperror.Internal("failed to fetch user")
	}
	return u, nil
}

func (s *ServiceImpl) FindAll(ctx context.Context) ([]User, error) {
	users, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, apperror.Internal("failed to fetch users")
	}
	return users, nil
}

type CreateUserInput struct {
	Name  string `json:"name" validate:"required,min=2"`
	Email string `json:"email" validate:"required,email"`
}

type UpdateUserInput struct {
	Name *string `json:"name" validate:"omitempty,min=2"`
}

func (i UpdateUserInput) isEmpty() bool {
	return i.Name == nil
}

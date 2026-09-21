package user

import (
	"context"
	"errors"

	"github.com/go-playground/validator/v10"
	"github.com/waynesouto/chronos/internal/shared/apperror"
	"gorm.io/gorm"
)

var validate = validator.New()

type CreateUserInput struct {
	Name  string `json:"name" validate:"required,min=2"`
	Email string `json:"email" validate:"required,email"`
}

type ServiceImpl struct {
	repo Repository
}

func NewService(repo Repository) *ServiceImpl {
	return &ServiceImpl{repo: repo}
}

func (s *ServiceImpl) CreateUser(ctx context.Context, input CreateUserInput) (*User, error) {
	if err := validate.Struct(input); err != nil {
		return nil, apperror.BadRequest(err.Error())
	}

	u := &User{
		Name:  input.Name,
		Email: input.Email,
	}
	if err := s.repo.Create(ctx, u); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, apperror.Conflict("email already exists")
		}
		return nil, apperror.Internal("failed to create user")
	}
	return u, nil
}

func (s *ServiceImpl) FindByID(ctx context.Context, id uint) (*User, error) {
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

package project

import (
	"context"
	"errors"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/waynesouto/chronos/internal/shared/apperror"
)

var validate = validator.New()

type ServiceImpl struct {
	repo Repository
}

func NewService(repo Repository) *ServiceImpl {
	return &ServiceImpl{repo: repo}
}

func (s *ServiceImpl) Create(ctx context.Context, input CreateProjectInput) (*Project, error) {
	if err := validate.Struct(input); err != nil {
		return nil, apperror.BadRequest(err.Error())
	}

	p := &Project{
		Name: input.Name,
	}
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, apperror.Internal("failed to create project")
	}
	return p, nil
}

func (s *ServiceImpl) Update(ctx context.Context, id uuid.UUID, input UpdateProjectInput) (*Project, error) {
	if input.isEmpty() {
		return nil, apperror.BadRequest("at least one field must be provided")
	}
	if err := validate.Struct(input); err != nil {
		return nil, apperror.BadRequest(err.Error())
	}

	if _, err := s.FindByID(ctx, id); err != nil {
		return nil, err
	}

	updated, err := s.repo.Update(ctx, id, input.Fields())
	if err != nil {
		return nil, apperror.Internal("failed to update project")
	}

	return updated, nil
}

func (s *ServiceImpl) FindByID(ctx context.Context, id uuid.UUID) (*Project, error) {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, apperror.NotFound("project not found")
		}
		return nil, apperror.Internal("failed to fetch project")
	}
	return p, nil
}

func (s *ServiceImpl) FindAll(ctx context.Context) ([]Project, error) {
	projects, err := s.repo.FindAll(ctx)
	if err != nil {
		return nil, apperror.Internal("failed to fetch projects")
	}
	return projects, nil
}

func (s *ServiceImpl) Delete(ctx context.Context, id uuid.UUID) error {
	if _, err := s.FindByID(ctx, id); err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return apperror.Internal("error to delete project")
	}

	return nil
}

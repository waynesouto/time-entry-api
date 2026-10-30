package project

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/waynesouto/chronos/internal/shared/apperror"
	"github.com/waynesouto/chronos/internal/shared/dto"
	"github.com/waynesouto/chronos/internal/shared/validation"
)

type ServiceImpl struct {
	repo Repository
}

func NewService(repo Repository) *ServiceImpl {
	return &ServiceImpl{repo: repo}
}

func (s *ServiceImpl) Create(ctx context.Context, input CreateProjectInput) (*Project, error) {
	if err := validation.Validate.Struct(input); err != nil {
		return nil, apperror.BadRequest(err.Error())
	}

	p := &Project{
		Name: input.Name,
	}
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, apperror.Internal("failed to create project", err)
	}
	return p, nil
}

func (s *ServiceImpl) Update(ctx context.Context, id uuid.UUID, input UpdateProjectInput) (*Project, error) {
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
		return nil, apperror.Internal("failed to update project", err)
	}

	return updated, nil
}

func (s *ServiceImpl) FindByID(ctx context.Context, id uuid.UUID) (*Project, error) {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, apperror.NotFound("project not found")
		}
		return nil, apperror.Internal("failed to fetch project", err)
	}
	return p, nil
}

func (s *ServiceImpl) List(ctx context.Context, input ListProjectsInput) (dto.Page[Project], error) {
	if err := validation.Validate.Struct(input); err != nil {
		return dto.Page[Project]{}, apperror.BadRequest(err.Error())
	}

	page, err := s.repo.List(ctx, input)
	if err != nil {
		return dto.Page[Project]{}, apperror.Internal("failed to list projects", err)
	}

	return page, nil
}

func (s *ServiceImpl) Delete(ctx context.Context, id uuid.UUID) error {
	if _, err := s.FindByID(ctx, id); err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return apperror.Internal("error to delete project", err)
	}

	return nil
}

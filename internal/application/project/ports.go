package project

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	Create(ctx context.Context, p *Project) error
	Update(ctx context.Context, id uuid.UUID, fields UpdateFields) (*Project, error)
	FindByID(ctx context.Context, id uuid.UUID) (*Project, error)
	FindAll(ctx context.Context) ([]Project, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type Service interface {
	Create(ctx context.Context, input CreateProjectInput) (*Project, error)
	Update(ctx context.Context, id uuid.UUID, fields UpdateProjectInput) (*Project, error)
	FindByID(ctx context.Context, id uuid.UUID) (*Project, error)
	FindAll(ctx context.Context) ([]Project, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type UpdateFields struct {
	Name     *string
	IsActive *bool
}

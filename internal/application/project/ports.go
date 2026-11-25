package project

import (
	"context"

	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/application/permission"
	"github.com/waynesouto/time-entry-api/internal/shared/dto"
)

type Repository interface {
	Create(ctx context.Context, p *Project) error
	Update(ctx context.Context, id uuid.UUID, fields UpdateFields) (*Project, error)
	FindByID(ctx context.Context, id uuid.UUID) (*Project, error)
	FindByUserAndPermission(ctx context.Context, userID uuid.UUID, p permission.Permission) ([]Project, error)
	FindExistingIDs(ctx context.Context, ids uuid.UUIDs) (uuid.UUIDs, error)
	List(ctx context.Context, input ListProjectsInput) (dto.Page[Project], error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type Service interface {
	Create(ctx context.Context, input CreateProjectInput) (*Project, error)
	Update(ctx context.Context, id uuid.UUID, fields UpdateProjectInput) (*Project, error)
	FindByID(ctx context.Context, id uuid.UUID) (*Project, error)
	FindTimeEntryProjectsByUserID(ctx context.Context, userID uuid.UUID) ([]Project, error)
	FindMissing(ctx context.Context, ids uuid.UUIDs) (uuid.UUIDs, error)
	List(ctx context.Context, input ListProjectsInput) (dto.Page[Project], error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type UpdateFields struct {
	Name     *string
	IsActive *bool
}

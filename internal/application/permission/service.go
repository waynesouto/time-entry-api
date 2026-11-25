package permission

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/application/user"
	"github.com/waynesouto/time-entry-api/internal/shared/apperror"
	"github.com/waynesouto/time-entry-api/internal/shared/validation"
)

type projectLookup interface {
	FindMissing(ctx context.Context, ids uuid.UUIDs) (uuid.UUIDs, error)
}

type ServiceImpl struct {
	repo           Repository
	userService    user.Service
	projectService projectLookup
}

func NewService(
	repo Repository,
	userService user.Service,
	projectService projectLookup,
) *ServiceImpl {
	return &ServiceImpl{
		repo:           repo,
		userService:    userService,
		projectService: projectService,
	}
}

func (s *ServiceImpl) Set(ctx context.Context, callerID, targetID uuid.UUID, input SetUserPermissionsInput) ([]Grant, error) {
	if err := validation.Validate.Struct(input); err != nil {
		return nil, apperror.BadRequest(err.Error())
	}
	if _, err := s.userService.FindByID(ctx, targetID); err != nil {
		return nil, err
	}

	grants, err := s.normalizeGrants(ctx, input.Permissions)
	if err != nil {
		return nil, err
	}

	if callerID == targetID && !hasGlobal(grants, Manage) {
		return nil, apperror.Forbidden("you cannot remove your own " + string(Manage))
	}

	if err := s.repo.Replace(ctx, targetID, grants); err != nil {
		return nil, apperror.Internal("failed to update permissions", err)
	}

	return grants, nil
}

func (s *ServiceImpl) Has(ctx context.Context, userID uuid.UUID, p Permission, projectID *uuid.UUID) (bool, error) {
	return s.repo.Has(ctx, userID, p, projectID)
}

func (s *ServiceImpl) FindByUserID(ctx context.Context, userID uuid.UUID) ([]UserPermission, error) {
	perms, err := s.repo.FindByUserID(ctx, userID)
	if err != nil {
		return nil, apperror.Internal("failed to fetch user permissions", err)
	}
	return perms, nil
}

func (s *ServiceImpl) normalizeGrants(ctx context.Context, in []Grant) ([]Grant, error) {
	seen := make(map[string]struct{}, len(in))
	seenProjects := make(map[uuid.UUID]struct{})
	grants := make([]Grant, 0, len(in))
	projectIDs := make(uuid.UUIDs, 0)

	for _, g := range in {
		if err := g.Validate(); err != nil {
			return nil, apperror.BadRequest(err.Error())
		}

		k := g.Key()
		if _, dup := seen[k]; dup {
			continue
		}
		seen[k] = struct{}{}
		grants = append(grants, g)

		if g.ProjectID != nil {
			if _, ok := seenProjects[*g.ProjectID]; !ok {
				seenProjects[*g.ProjectID] = struct{}{}
				projectIDs = append(projectIDs, *g.ProjectID)
			}
		}
	}

	if len(projectIDs) > 0 {
		missing, err := s.projectService.FindMissing(ctx, projectIDs)
		if err != nil {
			return nil, err
		}
		if len(missing) > 0 {
			return nil, apperror.NotFound("projects not found: " + strings.Join(missing.Strings(), ", "))
		}
	}

	return grants, nil
}

func hasGlobal(grants []Grant, p Permission) bool {
	for _, g := range grants {
		if g.Permission == p && g.ProjectID == nil {
			return true
		}
	}
	return false
}

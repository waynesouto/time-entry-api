package permission

import (
	"context"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/waynesouto/chronos/internal/application/user"
	"github.com/waynesouto/chronos/internal/shared/apperror"
)

var validate = validator.New()

type ServiceImpl struct {
	repo        Repository
	userService user.Service
}

func NewService(repo Repository, userService user.Service) *ServiceImpl {
	return &ServiceImpl{
		repo:        repo,
		userService: userService,
	}
}

func (s *ServiceImpl) Set(ctx context.Context, callerID, targetID uuid.UUID, input SetUserPermissionsInput) ([]Grant, error) {
	if err := validate.Struct(input); err != nil {
		return nil, apperror.BadRequest(err.Error())
	}
	if _, err := s.userService.FindByID(ctx, targetID); err != nil {
		return nil, err
	}

	seen := make(map[string]struct{}, len(input.Permissions))
	desired := make([]Grant, 0, len(input.Permissions))

	for _, g := range input.Permissions {
		if err := g.Validate(); err != nil {
			return nil, apperror.BadRequest(err.Error())
		}

		k := g.Key()
		if _, dup := seen[k]; dup {
			continue
		}
		seen[k] = struct{}{}
		desired = append(desired, g)
	}

	if callerID == targetID && !hasGlobal(desired, Manage) {
		return nil, apperror.Forbidden("you cannot remove your own " + string(Manage))
	}

	if err := s.repo.Replace(ctx, targetID, desired); err != nil {
		return nil, apperror.Internal("failed to update permissions")
	}

	return desired, nil
}

func hasGlobal(grants []Grant, p Permission) bool {
	for _, g := range grants {
		if g.Permission == p && g.ProjectID == nil {
			return true
		}
	}
	return false
}

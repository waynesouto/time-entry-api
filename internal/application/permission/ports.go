package permission

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	Has(ctx context.Context, userID uuid.UUID, p Permission, projectID *uuid.UUID) (bool, error)
	Replace(ctx context.Context, userID uuid.UUID, desired []Grant) error
	FindByUserID(ctx context.Context, userID uuid.UUID) ([]UserPermission, error)
}

type Service interface {
	Has(ctx context.Context, userID uuid.UUID, p Permission, projectID *uuid.UUID) (bool, error)
	Set(ctx context.Context, callerID, targetID uuid.UUID, input SetUserPermissionsInput) ([]Grant, error)
	FindByUserID(ctx context.Context, userID uuid.UUID) ([]UserPermission, error)
}

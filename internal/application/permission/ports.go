package permission

import (
	"context"

	"github.com/google/uuid"
)

type Repository interface {
	Has(ctx context.Context, userID uuid.UUID, p Permission, resourceID *uuid.UUID) (bool, error)
	Replace(ctx context.Context, userID uuid.UUID, desired []Grant) error
}

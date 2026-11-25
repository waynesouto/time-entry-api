package clock

import (
	"context"

	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/shared/date"
)

type Repository interface {
	Create(ctx context.Context, t *TimeEntry) error
	SumMinutesByDay(ctx context.Context, userID uuid.UUID, d date.Date) (int, error)
	FindByUserID(ctx context.Context, userID uuid.UUID, input FindByUserIDTimeEntriesInput) ([]TimeEntry, error)
}

type Service interface {
	Create(ctx context.Context, userID uuid.UUID, projectID uuid.UUID, input CreateTimeEntryInput) (*TimeEntry, error)
	FindByUserID(ctx context.Context, userID uuid.UUID, input FindByUserIDTimeEntriesInput) ([]TimeEntry, error)
}

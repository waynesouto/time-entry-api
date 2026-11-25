package event

import (
	"context"

	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/shared/date"
	"github.com/waynesouto/time-entry-api/internal/shared/dto"
)

type Repository interface {
	Create(ctx context.Context, e *Event) error
	Update(ctx context.Context, id uuid.UUID, fields UpdateFields) (*Event, error)
	FindByID(ctx context.Context, id uuid.UUID) (*Event, error)
	FindBlocking(ctx context.Context, userID uuid.UUID, d date.Date) (*Event, error)
	List(ctx context.Context, input ListEventsInput) (dto.Page[Event], error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type Service interface {
	Create(ctx context.Context, input CreateEventInput) (*Event, error)
	Update(ctx context.Context, id uuid.UUID, fields UpdateEventInput) (*Event, error)
	FindByID(ctx context.Context, id uuid.UUID) (*Event, error)
	FindBlocking(ctx context.Context, userID uuid.UUID, d date.Date) (*Event, error)
	List(ctx context.Context, input ListEventsInput) (dto.Page[Event], error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type UpdateFields struct {
	Name      *string
	Type      *Type
	StartDate *date.Date
	EndDate   *date.Date
}

package event

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/application/user"
	"github.com/waynesouto/time-entry-api/internal/shared/apperror"
	"github.com/waynesouto/time-entry-api/internal/shared/date"
	"github.com/waynesouto/time-entry-api/internal/shared/dto"
	"github.com/waynesouto/time-entry-api/internal/shared/validation"
)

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

func (s *ServiceImpl) Create(ctx context.Context, input CreateEventInput) (*Event, error) {
	if err := validation.Validate.Struct(input); err != nil {
		return nil, apperror.BadRequest(err.Error())
	}
	if !input.Type.IsValid() {
		return nil, apperror.BadRequest("unknown type " + string(input.Type))
	}
	if input.Type.IsPersonal() && input.UserID == nil {
		return nil, apperror.BadRequest("userId is required for " + string(input.Type))
	}
	if !input.Type.IsPersonal() && input.UserID != nil {
		return nil, apperror.BadRequest("userId is not allowed for " + string(input.Type))
	}
	if input.EndDate.Time().Before(input.StartDate.Time()) {
		return nil, apperror.BadRequest("endDate must be on or after startDate")
	}

	if input.UserID != nil {
		if _, err := s.userService.FindByID(ctx, *input.UserID); err != nil {
			return nil, err
		}
	}

	e := &Event{
		Name:      input.Name,
		Type:      input.Type,
		StartDate: input.StartDate,
		EndDate:   input.EndDate,
		UserID:    input.UserID,
	}
	if err := s.repo.Create(ctx, e); err != nil {
		return nil, apperror.Internal("failed to create event", err)
	}
	return e, nil
}

func (s *ServiceImpl) Update(ctx context.Context, id uuid.UUID, input UpdateEventInput) (*Event, error) {
	if input.isEmpty() {
		return nil, apperror.BadRequest("at least one field be provided")
	}
	if err := validation.Validate.Struct(input); err != nil {
		return nil, apperror.BadRequest(err.Error())
	}

	current, err := s.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	start, end := current.StartDate, current.EndDate
	if input.StartDate != nil {
		start = *input.StartDate
	}
	if input.EndDate != nil {
		end = *input.EndDate
	}
	if end.Time().Before(start.Time()) {
		return nil, apperror.BadRequest("endDate must be on or after startDate")
	}

	updated, err := s.repo.Update(ctx, id, input.Fields())
	if err != nil {
		return nil, apperror.Internal("failed to update event", err)
	}

	return updated, nil
}

func (s *ServiceImpl) FindBlocking(ctx context.Context, userID uuid.UUID, d date.Date) (*Event, error) {
	e, err := s.repo.FindBlocking(ctx, userID, d)
	if err != nil {
		return nil, apperror.Internal("failed to check events", err)
	}
	return e, nil
}

func (s *ServiceImpl) FindByID(ctx context.Context, id uuid.UUID) (*Event, error) {
	e, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, apperror.NotFound("event not found")
		}
		return nil, apperror.Internal("failed to fetch event", err)
	}
	return e, nil
}

func (s *ServiceImpl) List(ctx context.Context, input ListEventsInput) (dto.Page[Event], error) {
	if err := validation.Validate.Struct(input); err != nil {
		return dto.Page[Event]{}, apperror.BadRequest(err.Error())
	}
	if input.Type != nil && !input.Type.IsValid() {
		return dto.Page[Event]{}, apperror.BadRequest("unknown type " + string(*input.Type))
	}

	page, err := s.repo.List(ctx, input)
	if err != nil {
		return dto.Page[Event]{}, apperror.Internal("failed to list events", err)
	}

	return page, nil
}

func (s *ServiceImpl) Delete(ctx context.Context, id uuid.UUID) error {
	if _, err := s.FindByID(ctx, id); err != nil {
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return apperror.Internal("error to delete event", err)
	}

	return nil
}

func (s *ServiceImpl) validateType(t Type, userID *uuid.UUID) error {

	return nil
}

package clock

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/application/event"
	"github.com/waynesouto/time-entry-api/internal/application/project"
	"github.com/waynesouto/time-entry-api/internal/application/user"
	"github.com/waynesouto/time-entry-api/internal/shared/apperror"
	"github.com/waynesouto/time-entry-api/internal/shared/date"
	"github.com/waynesouto/time-entry-api/internal/shared/validation"
)

type ServiceImpl struct {
	repo           Repository
	projectService project.Service
	eventService   event.Service
	userService    user.Service
	loc            *time.Location
}

func NewService(
	repo Repository,
	projectService project.Service,
	eventService event.Service,
	userService user.Service,
	loc *time.Location,
) *ServiceImpl {
	return &ServiceImpl{
		repo:           repo,
		projectService: projectService,
		eventService:   eventService,
		userService:    userService,
		loc:            loc,
	}
}

func (s *ServiceImpl) Create(
	ctx context.Context,
	userID uuid.UUID,
	projectID uuid.UUID,
	input CreateTimeEntryInput,
) (*TimeEntry, error) {
	if err := validation.Validate.Struct(input); err != nil {
		return nil, apperror.BadRequest(err.Error())
	}
	if input.WorkDate.Time().After(date.Today(s.loc).Time()) {
		return nil, apperror.BadRequest("workDate cannot be in the future")
	}

	p, err := s.projectService.FindByID(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if !p.IsActive {
		return nil, apperror.Conflict("project is inactive")
	}

	blockingEvent, err := s.eventService.FindBlocking(ctx, userID, input.WorkDate)
	if err != nil {
		return nil, err
	}
	if blockingEvent != nil {
		return nil, apperror.Conflict("blocked by event " + blockingEvent.Name)
	}

	u, err := s.userService.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	sum, err := s.repo.SumMinutesByDay(ctx, userID, input.WorkDate)
	if err != nil {
		return nil, apperror.Internal("failed to sum minutes", err)
	}
	if sum+input.Minutes > u.DailyMinutes && input.Note == nil {
		return nil, apperror.BadRequest("note is required when exceeding daily minutes")
	}

	t := &TimeEntry{
		UserID:    userID,
		ProjectID: projectID,
		WorkDate:  input.WorkDate,
		Minutes:   input.Minutes,
		Note:      input.Note,
	}
	if err := s.repo.Create(ctx, t); err != nil {
		return nil, apperror.Internal("failed to create time entry", err)
	}
	return t, nil
}

func (s *ServiceImpl) FindByUserID(
	ctx context.Context,
	userID uuid.UUID,
	input FindByUserIDTimeEntriesInput,
) ([]TimeEntry, error) {
	if err := validation.Validate.Struct(input); err != nil {
		return []TimeEntry{}, apperror.BadRequest(err.Error())
	}

	to := input.To.Time()
	from := input.From.Time()
	if to.Before(from) {
		return nil, apperror.BadRequest("'to' must be on or after 'from'")
	}
	if to.Sub(from).Hours()/24 > 31 {
		return nil, apperror.BadRequest("interval of dates cannot be above 31 days")
	}

	entries, err := s.repo.FindByUserID(ctx, userID, input)
	if err != nil {
		return []TimeEntry{}, apperror.Internal("failed to fetch time entries", err)
	}

	return entries, nil
}

package event

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/application/user"
	"github.com/waynesouto/time-entry-api/internal/shared/apperror"
	"github.com/waynesouto/time-entry-api/internal/shared/date"
	"github.com/waynesouto/time-entry-api/internal/shared/dto"
)

type eventRepositoryFake struct {
	byID        *Event
	findByIDErr error
	created     *Event
	createErr   error
	updated     *Event
	updateErr   error
	blocking    *Event
	blockingErr error
	page        dto.Page[Event]
	listErr     error
	deleteErr   error
	deleteCalls int
}

func (f *eventRepositoryFake) Create(_ context.Context, e *Event) error {
	if f.createErr != nil {
		return f.createErr
	}
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	f.created = e
	return nil
}

func (f *eventRepositoryFake) Update(context.Context, uuid.UUID, UpdateFields) (*Event, error) {
	return f.updated, f.updateErr
}

func (f *eventRepositoryFake) FindByID(context.Context, uuid.UUID) (*Event, error) {
	if f.findByIDErr != nil {
		return nil, f.findByIDErr
	}
	if f.byID == nil {
		return nil, ErrNotFound
	}
	return f.byID, nil
}

func (f *eventRepositoryFake) FindBlocking(context.Context, uuid.UUID, date.Date) (*Event, error) {
	return f.blocking, f.blockingErr
}

func (f *eventRepositoryFake) List(context.Context, ListEventsInput) (dto.Page[Event], error) {
	return f.page, f.listErr
}

func (f *eventRepositoryFake) Delete(context.Context, uuid.UUID) error {
	f.deleteCalls++
	return f.deleteErr
}

type eventUserServiceFake struct {
	user.Service
	findErr error
}

func (f eventUserServiceFake) FindByID(context.Context, uuid.UUID) (*user.User, error) {
	if f.findErr != nil {
		return nil, f.findErr
	}
	return &user.User{}, nil
}

func TestCreateValidatesEventRules(t *testing.T) {
	userID := uuid.New()
	valid := validCreateEvent(t)
	tests := []struct {
		name       string
		input      CreateEventInput
		userErr    error
		repoErr    error
		wantStatus int
	}{
		{
			name:       "invalid input",
			input:      CreateEventInput{Name: "A", Type: NationalHoliday, StartDate: valid.StartDate, EndDate: valid.EndDate},
			wantStatus: 400,
		},
		{
			name: "unknown type",
			input: func() CreateEventInput {
				input := valid
				input.Type = Type("UNKNOWN")
				return input
			}(),
			wantStatus: 400,
		},
		{
			name: "personal event requires user",
			input: func() CreateEventInput {
				input := valid
				input.Type = Vacation
				return input
			}(),
			wantStatus: 400,
		},
		{
			name: "global event disallows user",
			input: func() CreateEventInput {
				input := valid
				input.UserID = &userID
				return input
			}(),
			wantStatus: 400,
		},
		{
			name: "end date precedes start date",
			input: func() CreateEventInput {
				input := valid
				input.StartDate = mustEventDate(t, "2026-03-10")
				input.EndDate = mustEventDate(t, "2026-03-09")
				return input
			}(),
			wantStatus: 400,
		},
		{
			name:       "user lookup fails",
			input:      personalCreateEvent(t, userID),
			userErr:    apperror.NotFound("user not found"),
			wantStatus: 404,
		},
		{
			name:       "repository create fails",
			input:      valid,
			repoErr:    errors.New("database unavailable"),
			wantStatus: 500,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &eventRepositoryFake{createErr: tt.repoErr}
			service := NewService(repo, eventUserServiceFake{findErr: tt.userErr})
			_, err := service.Create(context.Background(), tt.input)
			requireEventStatus(t, err, tt.wantStatus)
			if repo.created != nil {
				t.Fatal("invalid event must not be persisted")
			}
		})
	}
}

func TestCreatePersistsValidGlobalAndPersonalEvents(t *testing.T) {
	userID := uuid.New()
	tests := []struct {
		name  string
		input CreateEventInput
	}{
		{name: "national holiday", input: validCreateEvent(t)},
		{name: "vacation", input: personalCreateEvent(t, userID)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &eventRepositoryFake{}
			created, err := NewService(repo, eventUserServiceFake{}).Create(context.Background(), tt.input)
			if err != nil {
				t.Fatalf("Create returned error: %v", err)
			}
			if created.Name != tt.input.Name || created.Type != tt.input.Type || created.ID == uuid.Nil {
				t.Fatalf("created event = %+v", created)
			}
			if repo.created != created {
				t.Fatal("expected created event to be persisted")
			}
		})
	}
}

func TestUpdateValidatesDatesAndMapsRepositoryErrors(t *testing.T) {
	id := uuid.New()
	name := "Updated event"
	invalidName := "A"
	start := mustEventDate(t, "2026-03-10")
	end := mustEventDate(t, "2026-02-28")
	current := &Event{
		ID: id, Name: "Holiday", Type: NationalHoliday,
		StartDate: mustEventDate(t, "2026-03-01"), EndDate: mustEventDate(t, "2026-03-05"),
	}
	tests := []struct {
		name       string
		repo       *eventRepositoryFake
		input      UpdateEventInput
		wantStatus int
	}{
		{name: "empty update", repo: &eventRepositoryFake{}, wantStatus: 400},
		{
			name:       "invalid name",
			repo:       &eventRepositoryFake{},
			input:      UpdateEventInput{Name: &invalidName},
			wantStatus: 400,
		},
		{
			name:       "event not found",
			repo:       &eventRepositoryFake{findByIDErr: ErrNotFound},
			input:      UpdateEventInput{Name: &name},
			wantStatus: 404,
		},
		{
			name:       "end date before current start date",
			repo:       &eventRepositoryFake{byID: current},
			input:      UpdateEventInput{EndDate: &end},
			wantStatus: 400,
		},
		{
			name:       "new start date after current end date",
			repo:       &eventRepositoryFake{byID: current},
			input:      UpdateEventInput{StartDate: &start},
			wantStatus: 400,
		},
		{
			name:       "repository update fails",
			repo:       &eventRepositoryFake{byID: current, updateErr: errors.New("database unavailable")},
			input:      UpdateEventInput{Name: &name},
			wantStatus: 500,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewService(tt.repo, eventUserServiceFake{}).Update(context.Background(), id, tt.input)
			requireEventStatus(t, err, tt.wantStatus)
		})
	}

	want := &Event{ID: id, Name: name}
	got, err := NewService(&eventRepositoryFake{byID: current, updated: want}, eventUserServiceFake{}).
		Update(context.Background(), id, UpdateEventInput{Name: &name})
	if err != nil || got != want {
		t.Fatalf("Update = %v, %v; want %v, nil", got, err, want)
	}
}

func TestFindBlockingMapsRepositoryResults(t *testing.T) {
	want := &Event{Name: "Holiday"}
	got, err := NewService(&eventRepositoryFake{blocking: want}, eventUserServiceFake{}).
		FindBlocking(context.Background(), uuid.New(), mustEventDate(t, "2026-03-01"))
	if err != nil || got != want {
		t.Fatalf("FindBlocking = %v, %v; want %v, nil", got, err, want)
	}

	_, err = NewService(&eventRepositoryFake{blockingErr: errors.New("database unavailable")}, eventUserServiceFake{}).
		FindBlocking(context.Background(), uuid.New(), mustEventDate(t, "2026-03-01"))
	requireEventStatus(t, err, 500)
}

func TestFindByIDMapsRepositoryResults(t *testing.T) {
	id := uuid.New()
	for _, tt := range []struct {
		name string
		err  error
		want int
	}{
		{name: "not found", err: ErrNotFound, want: 404},
		{name: "repository failure", err: errors.New("database unavailable"), want: 500},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewService(&eventRepositoryFake{findByIDErr: tt.err}, eventUserServiceFake{}).
				FindByID(context.Background(), id)
			requireEventStatus(t, err, tt.want)
		})
	}
	want := &Event{ID: id, Name: "Holiday"}
	got, err := NewService(&eventRepositoryFake{byID: want}, eventUserServiceFake{}).
		FindByID(context.Background(), id)
	if err != nil || got != want {
		t.Fatalf("FindByID = %v, %v; want %v, nil", got, err, want)
	}
}

func TestListValidatesAndMapsRepositoryResults(t *testing.T) {
	_, err := NewService(&eventRepositoryFake{}, eventUserServiceFake{}).List(context.Background(), ListEventsInput{
		Paginator: dto.Paginator{Size: 101},
	})
	requireEventStatus(t, err, 400)

	invalidType := Type("UNKNOWN")
	_, err = NewService(&eventRepositoryFake{}, eventUserServiceFake{}).
		List(context.Background(), ListEventsInput{Type: &invalidType})
	requireEventStatus(t, err, 400)

	_, err = NewService(&eventRepositoryFake{listErr: errors.New("database unavailable")}, eventUserServiceFake{}).
		List(context.Background(), ListEventsInput{})
	requireEventStatus(t, err, 500)

	want := dto.Page[Event]{Data: []Event{{Name: "Holiday"}}}
	got, err := NewService(&eventRepositoryFake{page: want}, eventUserServiceFake{}).
		List(context.Background(), ListEventsInput{})
	if err != nil || len(got.Data) != 1 || got.Data[0].Name != "Holiday" {
		t.Fatalf("List = %+v, %v", got, err)
	}
}

func TestDeleteChecksExistenceAndMapsRepositoryError(t *testing.T) {
	id := uuid.New()
	err := NewService(&eventRepositoryFake{findByIDErr: ErrNotFound}, eventUserServiceFake{}).
		Delete(context.Background(), id)
	requireEventStatus(t, err, 404)

	repo := &eventRepositoryFake{byID: &Event{ID: id}, deleteErr: errors.New("database unavailable")}
	requireEventStatus(t, NewService(repo, eventUserServiceFake{}).Delete(context.Background(), id), 500)
	if repo.deleteCalls != 1 {
		t.Fatalf("Delete calls = %d, want 1", repo.deleteCalls)
	}

	repo = &eventRepositoryFake{byID: &Event{ID: id}}
	if err := NewService(repo, eventUserServiceFake{}).Delete(context.Background(), id); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}
}

func validCreateEvent(t *testing.T) CreateEventInput {
	return CreateEventInput{
		Name: "National Holiday", Type: NationalHoliday,
		StartDate: mustEventDate(t, "2026-03-01"), EndDate: mustEventDate(t, "2026-03-02"),
	}
}

func personalCreateEvent(t *testing.T, userID uuid.UUID) CreateEventInput {
	input := validCreateEvent(t)
	input.Type = Vacation
	input.UserID = &userID
	return input
}

func mustEventDate(t *testing.T, value string) date.Date {
	t.Helper()
	parsed, err := date.Parse(value)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func requireEventStatus(t *testing.T, err error, want int) {
	t.Helper()
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("error = %v, want AppError with status %d", err, want)
	}
	if appErr.StatusCode != want {
		t.Fatalf("status = %d, want %d", appErr.StatusCode, want)
	}
}

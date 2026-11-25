package clock

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/application/event"
	"github.com/waynesouto/time-entry-api/internal/application/project"
	"github.com/waynesouto/time-entry-api/internal/application/user"
	"github.com/waynesouto/time-entry-api/internal/shared/apperror"
	"github.com/waynesouto/time-entry-api/internal/shared/date"
)

type timeEntryRepoFake struct {
	totalMinutes int
	sumErr       error
	createErr    error
	created      *TimeEntry
}

func (f *timeEntryRepoFake) Create(_ context.Context, entry *TimeEntry) error {
	if f.createErr != nil {
		return f.createErr
	}
	f.created = entry
	return nil
}

func (f *timeEntryRepoFake) SumMinutesByDay(context.Context, uuid.UUID, date.Date) (int, error) {
	return f.totalMinutes, f.sumErr
}

func (f *timeEntryRepoFake) FindByUserID(context.Context, uuid.UUID, FindByUserIDTimeEntriesInput) ([]TimeEntry, error) {
	return nil, nil
}

type projectServiceFake struct {
	project.Service
	value *project.Project
	err   error
}

func (f projectServiceFake) FindByID(context.Context, uuid.UUID) (*project.Project, error) {
	return f.value, f.err
}

type eventServiceFake struct {
	event.Service
	blocking *event.Event
	err      error
}

func (f eventServiceFake) FindBlocking(context.Context, uuid.UUID, date.Date) (*event.Event, error) {
	return f.blocking, f.err
}

type userServiceFake struct {
	user.Service
	value *user.User
	err   error
}

func (f userServiceFake) FindByID(context.Context, uuid.UUID) (*user.User, error) {
	return f.value, f.err
}

func newTimeEntryService(repo *timeEntryRepoFake, active bool, blocker *event.Event, dailyMinutes int) *ServiceImpl {
	return NewService(
		repo,
		projectServiceFake{value: &project.Project{IsActive: active}},
		eventServiceFake{blocking: blocker},
		userServiceFake{value: &user.User{DailyMinutes: dailyMinutes}},
		time.UTC,
	)
}

func todayUTC() date.Date {
	now := time.Now().UTC()
	return date.Date(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC))
}

func appStatus(err error) int {
	var appErr *apperror.AppError
	if errors.As(err, &appErr) {
		return appErr.StatusCode
	}
	return 0
}

func TestCreateTimeEntryRules(t *testing.T) {
	userID, projectID := uuid.New(), uuid.New()
	workDate := todayUTC()
	note := "additional work"

	tests := []struct {
		name        string
		active      bool
		blocker     *event.Event
		total       int
		input       CreateTimeEntryInput
		wantStatus  int
		wantCreated bool
	}{
		{
			name:        "creates valid entry",
			active:      true,
			input:       CreateTimeEntryInput{WorkDate: workDate, Minutes: 60},
			wantCreated: true,
		},
		{
			name:       "rejects future work date",
			active:     true,
			input:      CreateTimeEntryInput{WorkDate: date.Date(time.Now().UTC().AddDate(0, 0, 1)), Minutes: 60},
			wantStatus: 400,
		},
		{
			name:       "rejects inactive project",
			input:      CreateTimeEntryInput{WorkDate: workDate, Minutes: 60},
			wantStatus: 409,
		},
		{
			name:       "rejects blocking event",
			active:     true,
			blocker:    &event.Event{Name: "Vacation"},
			input:      CreateTimeEntryInput{WorkDate: workDate, Minutes: 60},
			wantStatus: 409,
		},
		{
			name:       "requires note above daily limit",
			active:     true,
			total:      480,
			input:      CreateTimeEntryInput{WorkDate: workDate, Minutes: 1},
			wantStatus: 400,
		},
		{
			name:        "allows exceeding daily limit with note",
			active:      true,
			total:       480,
			input:       CreateTimeEntryInput{WorkDate: workDate, Minutes: 1, Note: &note},
			wantCreated: true,
		},
		{
			name:       "rejects duration over one day",
			active:     true,
			input:      CreateTimeEntryInput{WorkDate: workDate, Minutes: 1441},
			wantStatus: 400,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &timeEntryRepoFake{totalMinutes: tt.total}
			service := newTimeEntryService(repo, tt.active, tt.blocker, 480)

			created, err := service.Create(context.Background(), userID, projectID, tt.input)
			if tt.wantStatus != 0 {
				if got := appStatus(err); got != tt.wantStatus {
					t.Fatalf("status = %d, want %d (err: %v)", got, tt.wantStatus, err)
				}
				if repo.created != nil {
					t.Fatal("repository Create was called for rejected input")
				}
				return
			}
			if err != nil {
				t.Fatalf("Create returned unexpected error: %v", err)
			}
			if !tt.wantCreated || created == nil || repo.created == nil {
				t.Fatal("expected time entry to be persisted")
			}
			if created.UserID != userID || created.ProjectID != projectID {
				t.Fatalf("created entry has unexpected owner/project: %+v", created)
			}
		})
	}
}

func TestFindByUserIDValidatesDateRange(t *testing.T) {
	repo := &timeEntryRepoFake{}
	service := newTimeEntryService(repo, true, nil, 480)
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name   string
		from   date.Date
		to     date.Date
		status int
	}{
		{name: "accepts a 31-day date difference", from: date.Date(base), to: date.Date(base.AddDate(0, 0, 31))},
		{name: "rejects reversed range", from: date.Date(base.AddDate(0, 0, 1)), to: date.Date(base), status: 400},
		{name: "rejects a 32-day date difference", from: date.Date(base), to: date.Date(base.AddDate(0, 0, 32)), status: 400},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := service.FindByUserID(context.Background(), uuid.New(), FindByUserIDTimeEntriesInput{
				From: tt.from,
				To:   tt.to,
			})
			if got := appStatus(err); got != tt.status {
				t.Fatalf("status = %d, want %d (err: %v)", got, tt.status, err)
			}
		})
	}
}

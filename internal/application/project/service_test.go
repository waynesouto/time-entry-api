package project

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/application/permission"
	"github.com/waynesouto/time-entry-api/internal/shared/apperror"
	"github.com/waynesouto/time-entry-api/internal/shared/dto"
)

type projectRepositoryFake struct {
	byID            *Project
	findByIDErr     error
	createErr       error
	updateErr       error
	updated         *Project
	projects        []Project
	findProjectsErr error
	existingIDs     uuid.UUIDs
	findIDsErr      error
	page            dto.Page[Project]
	listErr         error
	deleteErr       error
	permission      permission.Permission
	findIDsCalls    int
	deleteCalls     int
}

func (f *projectRepositoryFake) Create(_ context.Context, p *Project) error {
	if f.createErr != nil {
		return f.createErr
	}
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

func (f *projectRepositoryFake) Update(_ context.Context, _ uuid.UUID, _ UpdateFields) (*Project, error) {
	if f.updateErr != nil {
		return nil, f.updateErr
	}
	return f.updated, nil
}

func (f *projectRepositoryFake) FindByID(context.Context, uuid.UUID) (*Project, error) {
	if f.findByIDErr != nil {
		return nil, f.findByIDErr
	}
	if f.byID == nil {
		return nil, ErrNotFound
	}
	return f.byID, nil
}

func (f *projectRepositoryFake) FindByUserAndPermission(_ context.Context, _ uuid.UUID, p permission.Permission) ([]Project, error) {
	f.permission = p
	return f.projects, f.findProjectsErr
}

func (f *projectRepositoryFake) FindExistingIDs(context.Context, uuid.UUIDs) (uuid.UUIDs, error) {
	f.findIDsCalls++
	return f.existingIDs, f.findIDsErr
}

func (f *projectRepositoryFake) List(context.Context, ListProjectsInput) (dto.Page[Project], error) {
	return f.page, f.listErr
}

func (f *projectRepositoryFake) Delete(context.Context, uuid.UUID) error {
	f.deleteCalls++
	return f.deleteErr
}

func TestCreateValidatesAndMapsRepositoryErrors(t *testing.T) {
	_, err := NewService(&projectRepositoryFake{}).Create(context.Background(), CreateProjectInput{Name: "A"})
	requireProjectStatus(t, err, 400)

	_, err = NewService(&projectRepositoryFake{createErr: errors.New("database unavailable")}).
		Create(context.Background(), CreateProjectInput{Name: "Time Entry"})
	requireProjectStatus(t, err, 500)

	created, err := NewService(&projectRepositoryFake{}).Create(context.Background(), CreateProjectInput{Name: "Time Entry"})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if created.Name != "Time Entry" || created.ID == uuid.Nil {
		t.Fatalf("created project = %+v", created)
	}
}

func TestUpdateValidatesAndMapsRepositoryErrors(t *testing.T) {
	id := uuid.New()
	name := "Core"
	invalidName := "A"
	tests := []struct {
		name       string
		repo       *projectRepositoryFake
		input      UpdateProjectInput
		wantStatus int
	}{
		{name: "empty update", repo: &projectRepositoryFake{}, wantStatus: 400},
		{name: "invalid name", repo: &projectRepositoryFake{}, input: UpdateProjectInput{Name: &invalidName}, wantStatus: 400},
		{name: "project not found", repo: &projectRepositoryFake{findByIDErr: ErrNotFound}, input: UpdateProjectInput{Name: &name}, wantStatus: 404},
		{
			name:       "repository update fails",
			repo:       &projectRepositoryFake{byID: &Project{ID: id}, updateErr: errors.New("database unavailable")},
			input:      UpdateProjectInput{Name: &name},
			wantStatus: 500,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewService(tt.repo).Update(context.Background(), id, tt.input)
			requireProjectStatus(t, err, tt.wantStatus)
		})
	}

	want := &Project{ID: id, Name: name}
	got, err := NewService(&projectRepositoryFake{byID: &Project{ID: id}, updated: want}).
		Update(context.Background(), id, UpdateProjectInput{Name: &name})
	if err != nil || got != want {
		t.Fatalf("Update = %v, %v; want %v, nil", got, err, want)
	}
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
			_, err := NewService(&projectRepositoryFake{findByIDErr: tt.err}).FindByID(context.Background(), id)
			requireProjectStatus(t, err, tt.want)
		})
	}
	want := &Project{ID: id, Name: "Core"}
	got, err := NewService(&projectRepositoryFake{byID: want}).FindByID(context.Background(), id)
	if err != nil || got != want {
		t.Fatalf("FindByID = %v, %v; want %v, nil", got, err, want)
	}
}

func TestFindTimeEntryProjectsUsesClockPermission(t *testing.T) {
	want := []Project{{Name: "Core"}}
	repo := &projectRepositoryFake{projects: want}
	got, err := NewService(repo).FindTimeEntryProjectsByUserID(context.Background(), uuid.New())
	if err != nil || len(got) != 1 || got[0].Name != "Core" {
		t.Fatalf("FindTimeEntryProjectsByUserID = %v, %v", got, err)
	}
	if repo.permission != permission.ProjectClock {
		t.Fatalf("permission = %q, want %q", repo.permission, permission.ProjectClock)
	}

	_, err = NewService(&projectRepositoryFake{findProjectsErr: errors.New("database unavailable")}).
		FindTimeEntryProjectsByUserID(context.Background(), uuid.New())
	requireProjectStatus(t, err, 500)
}

func TestFindMissingReturnsOnlyUnknownIDs(t *testing.T) {
	id1, id2, id3 := uuid.New(), uuid.New(), uuid.New()
	repo := &projectRepositoryFake{existingIDs: uuid.UUIDs{id1, id3}}
	service := NewService(repo)

	missing, err := service.FindMissing(context.Background(), uuid.UUIDs{id1, id2, id3})
	if err != nil || len(missing) != 1 || missing[0] != id2 {
		t.Fatalf("FindMissing = %v, %v; want [%s]", missing, err, id2)
	}
	if _, err := service.FindMissing(context.Background(), nil); err != nil {
		t.Fatalf("FindMissing with no IDs returned error: %v", err)
	}
	if repo.findIDsCalls != 1 {
		t.Fatalf("FindExistingIDs calls = %d, want 1 for non-empty input", repo.findIDsCalls)
	}

	_, err = NewService(&projectRepositoryFake{findIDsErr: errors.New("database unavailable")}).
		FindMissing(context.Background(), uuid.UUIDs{id1})
	requireProjectStatus(t, err, 500)
}

func TestListValidatesAndMapsRepositoryResults(t *testing.T) {
	_, err := NewService(&projectRepositoryFake{}).List(context.Background(), ListProjectsInput{
		Paginator: dto.Paginator{Size: 101},
	})
	requireProjectStatus(t, err, 400)

	_, err = NewService(&projectRepositoryFake{listErr: errors.New("database unavailable")}).
		List(context.Background(), ListProjectsInput{})
	requireProjectStatus(t, err, 500)

	want := dto.Page[Project]{Data: []Project{{Name: "Core"}}}
	got, err := NewService(&projectRepositoryFake{page: want}).List(context.Background(), ListProjectsInput{})
	if err != nil || len(got.Data) != 1 || got.Data[0].Name != "Core" {
		t.Fatalf("List = %+v, %v", got, err)
	}
}

func TestDeleteChecksExistenceAndMapsRepositoryError(t *testing.T) {
	id := uuid.New()
	err := NewService(&projectRepositoryFake{findByIDErr: ErrNotFound}).Delete(context.Background(), id)
	requireProjectStatus(t, err, 404)

	repo := &projectRepositoryFake{byID: &Project{ID: id}, deleteErr: errors.New("database unavailable")}
	requireProjectStatus(t, NewService(repo).Delete(context.Background(), id), 500)
	if repo.deleteCalls != 1 {
		t.Fatalf("Delete calls = %d, want 1", repo.deleteCalls)
	}

	repo = &projectRepositoryFake{byID: &Project{ID: id}}
	if err := NewService(repo).Delete(context.Background(), id); err != nil {
		t.Fatalf("Delete returned error: %v", err)
	}
}

func requireProjectStatus(t *testing.T, err error, want int) {
	t.Helper()
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("error = %v, want AppError with status %d", err, want)
	}
	if appErr.StatusCode != want {
		t.Fatalf("status = %d, want %d", appErr.StatusCode, want)
	}
}

package user

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/shared/apperror"
	"github.com/waynesouto/time-entry-api/internal/shared/dto"
)

type userRepositoryFake struct {
	byEmail        *User
	findByEmailErr error
	byID           *User
	findByIDErr    error
	createErr      error
	updated        *User
	updateErr      error
	page           dto.Page[User]
	listErr        error
	deleteErr      error
	createCalls    int
	updateCalls    int
	deleteCalls    int
}

func (f *userRepositoryFake) Create(_ context.Context, u *User) error {
	f.createCalls++
	if f.createErr != nil {
		return f.createErr
	}
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

func (f *userRepositoryFake) Update(_ context.Context, id uuid.UUID, fields UpdateFields) (*User, error) {
	f.updateCalls++
	if f.updateErr != nil {
		return nil, f.updateErr
	}
	if f.updated != nil {
		return f.updated, nil
	}
	updated := *f.byID
	updated.ID = id
	if fields.Name != nil {
		updated.Name = *fields.Name
	}
	if fields.DailyMinutes != nil {
		updated.DailyMinutes = *fields.DailyMinutes
	}
	return &updated, nil
}

func (f *userRepositoryFake) FindByID(context.Context, uuid.UUID) (*User, error) {
	if f.findByIDErr != nil {
		return nil, f.findByIDErr
	}
	if f.byID == nil {
		return nil, ErrNotFound
	}
	return f.byID, nil
}

func (f *userRepositoryFake) FindByEmail(context.Context, string) (*User, error) {
	if f.findByEmailErr != nil {
		return nil, f.findByEmailErr
	}
	if f.byEmail == nil {
		return nil, ErrNotFound
	}
	return f.byEmail, nil
}

func (f *userRepositoryFake) List(context.Context, ListUsersInput) (dto.Page[User], error) {
	return f.page, f.listErr
}

func (f *userRepositoryFake) Delete(context.Context, uuid.UUID) error {
	f.deleteCalls++
	return f.deleteErr
}

func TestCreateValidatesAndHandlesRepositoryResults(t *testing.T) {
	tests := []struct {
		name       string
		input      CreateUserInput
		repo       *userRepositoryFake
		wantStatus int
		wantCalls  int
	}{
		{
			name:       "invalid input",
			input:      CreateUserInput{Name: "A", Email: "bad-email"},
			repo:       &userRepositoryFake{},
			wantStatus: 400,
		},
		{
			name:       "existing email",
			input:      CreateUserInput{Name: "Ada", Email: "ada@example.com"},
			repo:       &userRepositoryFake{byEmail: &User{Email: "ada@example.com"}},
			wantStatus: 409,
		},
		{
			name:       "email lookup fails",
			input:      CreateUserInput{Name: "Ada", Email: "ada@example.com"},
			repo:       &userRepositoryFake{findByEmailErr: errors.New("database unavailable")},
			wantStatus: 500,
		},
		{
			name:       "create reports duplicate email",
			input:      CreateUserInput{Name: "Ada", Email: "ada@example.com"},
			repo:       &userRepositoryFake{createErr: ErrEmailAlreadyInUse},
			wantStatus: 409,
			wantCalls:  1,
		},
		{
			name:       "create fails",
			input:      CreateUserInput{Name: "Ada", Email: "ada@example.com"},
			repo:       &userRepositoryFake{createErr: errors.New("database unavailable")},
			wantStatus: 500,
			wantCalls:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewService(tt.repo).Create(context.Background(), tt.input)
			requireUserStatus(t, err, tt.wantStatus)
			if tt.repo.createCalls != tt.wantCalls {
				t.Fatalf("Create calls = %d, want %d", tt.repo.createCalls, tt.wantCalls)
			}
		})
	}

	repo := &userRepositoryFake{}
	created, err := NewService(repo).Create(context.Background(), CreateUserInput{
		Name: "Ada Lovelace", Email: "ada@example.com",
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if created.Name != "Ada Lovelace" || created.Email != "ada@example.com" {
		t.Fatalf("created user = %+v", created)
	}
}

func TestUpdateValidatesAndMapsRepositoryErrors(t *testing.T) {
	id := uuid.New()
	name := "Ada Lovelace"
	invalidName := "A"
	minutes := 480
	invalidMinutes := 0
	tests := []struct {
		name       string
		repo       *userRepositoryFake
		input      UpdateUserInput
		wantStatus int
		wantCalls  int
	}{
		{name: "empty update", repo: &userRepositoryFake{}, wantStatus: 400},
		{
			name:       "invalid name",
			repo:       &userRepositoryFake{},
			input:      UpdateUserInput{Name: &invalidName},
			wantStatus: 400,
		},
		{
			name:       "invalid daily minutes",
			repo:       &userRepositoryFake{},
			input:      UpdateUserInput{DailyMinutes: &invalidMinutes},
			wantStatus: 400,
		},
		{
			name:       "user not found",
			repo:       &userRepositoryFake{findByIDErr: ErrNotFound},
			input:      UpdateUserInput{Name: &name},
			wantStatus: 404,
		},
		{
			name:       "repository update reports missing user",
			repo:       &userRepositoryFake{byID: &User{ID: id}, updateErr: ErrNotFound},
			input:      UpdateUserInput{Name: &name},
			wantStatus: 404,
			wantCalls:  1,
		},
		{
			name:       "repository update fails",
			repo:       &userRepositoryFake{byID: &User{ID: id}, updateErr: errors.New("database unavailable")},
			input:      UpdateUserInput{DailyMinutes: &minutes},
			wantStatus: 500,
			wantCalls:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewService(tt.repo).Update(context.Background(), id, tt.input)
			requireUserStatus(t, err, tt.wantStatus)
			if tt.repo.updateCalls != tt.wantCalls {
				t.Fatalf("Update calls = %d, want %d", tt.repo.updateCalls, tt.wantCalls)
			}
		})
	}

	repo := &userRepositoryFake{byID: &User{ID: id, Name: "Ada"}}
	updated, err := NewService(repo).Update(context.Background(), id, UpdateUserInput{Name: &name})
	if err != nil {
		t.Fatalf("Update returned error: %v", err)
	}
	if updated.Name != name {
		t.Fatalf("updated name = %q, want %q", updated.Name, name)
	}
}

func TestFindByIDMapsRepositoryResults(t *testing.T) {
	id := uuid.New()
	tests := []struct {
		name       string
		repo       *userRepositoryFake
		wantStatus int
	}{
		{name: "not found", repo: &userRepositoryFake{findByIDErr: ErrNotFound}, wantStatus: 404},
		{name: "repository failure", repo: &userRepositoryFake{findByIDErr: errors.New("database unavailable")}, wantStatus: 500},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewService(tt.repo).FindByID(context.Background(), id)
			requireUserStatus(t, err, tt.wantStatus)
		})
	}

	want := &User{ID: id, Name: "Ada"}
	got, err := NewService(&userRepositoryFake{byID: want}).FindByID(context.Background(), id)
	if err != nil || got != want {
		t.Fatalf("FindByID = %v, %v; want %v, nil", got, err, want)
	}
}

func TestListValidatesAndMapsRepositoryResults(t *testing.T) {
	_, err := NewService(&userRepositoryFake{}).List(context.Background(), ListUsersInput{
		Paginator: dto.Paginator{Size: 101},
	})
	requireUserStatus(t, err, 400)

	_, err = NewService(&userRepositoryFake{listErr: errors.New("database unavailable")}).
		List(context.Background(), ListUsersInput{})
	requireUserStatus(t, err, 500)

	want := dto.Page[User]{Data: []User{{Name: "Ada"}}}
	got, err := NewService(&userRepositoryFake{page: want}).List(context.Background(), ListUsersInput{})
	if err != nil || len(got.Data) != 1 || got.Data[0].Name != "Ada" {
		t.Fatalf("List = %+v, %v; want page containing Ada", got, err)
	}
}

func TestDeleteChecksExistenceAndMapsRepositoryError(t *testing.T) {
	id := uuid.New()
	tests := []struct {
		name      string
		repo      *userRepositoryFake
		wantError bool
		wantCalls int
	}{
		{name: "user not found", repo: &userRepositoryFake{findByIDErr: ErrNotFound}, wantError: true},
		{name: "delete fails", repo: &userRepositoryFake{byID: &User{ID: id}, deleteErr: errors.New("database unavailable")}, wantError: true, wantCalls: 1},
		{name: "delete succeeds", repo: &userRepositoryFake{byID: &User{ID: id}}, wantCalls: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewService(tt.repo).Delete(context.Background(), id)
			if tt.wantError {
				requireUserStatus(t, err, map[bool]int{true: 500, false: 404}[tt.repo.deleteCalls > 0])
			} else if err != nil {
				t.Fatalf("Delete returned error: %v", err)
			}
			if tt.repo.deleteCalls != tt.wantCalls {
				t.Fatalf("Delete calls = %d, want %d", tt.repo.deleteCalls, tt.wantCalls)
			}
		})
	}
}

func requireUserStatus(t *testing.T, err error, want int) {
	t.Helper()
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("error = %v, want AppError with status %d", err, want)
	}
	if appErr.StatusCode != want {
		t.Fatalf("status = %d, want %d", appErr.StatusCode, want)
	}
}

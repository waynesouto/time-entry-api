package permission

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/application/user"
	"github.com/waynesouto/time-entry-api/internal/shared/apperror"
)

type permissionRepositoryFake struct {
	replaced []Grant
	err      error
}

func (f *permissionRepositoryFake) Has(context.Context, uuid.UUID, Permission, *uuid.UUID) (bool, error) {
	return false, nil
}

func (f *permissionRepositoryFake) Replace(_ context.Context, _ uuid.UUID, grants []Grant) error {
	f.replaced = grants
	return f.err
}

func (f *permissionRepositoryFake) FindByUserID(context.Context, uuid.UUID) ([]UserPermission, error) {
	return nil, nil
}

type permissionUserServiceFake struct {
	user.Service
	err error
}

func (f permissionUserServiceFake) FindByID(context.Context, uuid.UUID) (*user.User, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &user.User{}, nil
}

type projectLookupFake struct {
	missing uuid.UUIDs
	err     error
	checked uuid.UUIDs
}

func (f *projectLookupFake) FindMissing(_ context.Context, ids uuid.UUIDs) (uuid.UUIDs, error) {
	f.checked = ids
	return f.missing, f.err
}

func permissionStatus(err error) int {
	var appErr *apperror.AppError
	if errors.As(err, &appErr) {
		return appErr.StatusCode
	}
	return 0
}

func TestSetPermissionsProtectsSelfManageGrant(t *testing.T) {
	userID := uuid.New()
	repo := &permissionRepositoryFake{}
	service := NewService(repo, permissionUserServiceFake{}, &projectLookupFake{})

	_, err := service.Set(context.Background(), userID, userID, SetUserPermissionsInput{
		Permissions: []Grant{{Permission: UserRead}},
	})
	if got := permissionStatus(err); got != 403 {
		t.Fatalf("status = %d, want 403 (err: %v)", got, err)
	}
	if repo.replaced != nil {
		t.Fatal("permission repository must not be updated when caller removes own manage grant")
	}
}

func TestSetPermissionsDeduplicatesAndValidatesProjectGrants(t *testing.T) {
	userID, projectID := uuid.New(), uuid.New()
	grant := Grant{Permission: ProjectClock, ProjectID: &projectID}
	repo := &permissionRepositoryFake{}
	projects := &projectLookupFake{}
	service := NewService(repo, permissionUserServiceFake{}, projects)

	result, err := service.Set(context.Background(), uuid.New(), userID, SetUserPermissionsInput{
		Permissions: []Grant{grant, grant},
	})
	if err != nil {
		t.Fatalf("Set returned unexpected error: %v", err)
	}
	if len(result) != 1 || len(repo.replaced) != 1 {
		t.Fatalf("duplicate grants were not collapsed: result=%v persisted=%v", result, repo.replaced)
	}
	if len(projects.checked) != 1 || projects.checked[0] != projectID {
		t.Fatalf("project IDs checked = %v, want [%s]", projects.checked, projectID)
	}
}

func TestSetPermissionsRejectsInvalidOrMissingProjectGrant(t *testing.T) {
	userID, projectID := uuid.New(), uuid.New()

	tests := []struct {
		name   string
		grant  Grant
		lookup *projectLookupFake
		status int
	}{
		{
			name:   "resource permission requires project",
			grant:  Grant{Permission: ProjectClock},
			lookup: &projectLookupFake{},
			status: 400,
		},
		{
			name:   "global permission disallows project",
			grant:  Grant{Permission: UserRead, ProjectID: &projectID},
			lookup: &projectLookupFake{},
			status: 400,
		},
		{
			name:   "missing project is not found",
			grant:  Grant{Permission: ProjectClock, ProjectID: &projectID},
			lookup: &projectLookupFake{missing: uuid.UUIDs{projectID}},
			status: 404,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &permissionRepositoryFake{}
			service := NewService(repo, permissionUserServiceFake{}, tt.lookup)
			_, err := service.Set(context.Background(), uuid.New(), userID, SetUserPermissionsInput{
				Permissions: []Grant{tt.grant},
			})
			if got := permissionStatus(err); got != tt.status {
				t.Fatalf("status = %d, want %d (err: %v)", got, tt.status, err)
			}
			if repo.replaced != nil {
				t.Fatal("repository must not be updated for invalid permissions")
			}
		})
	}
}

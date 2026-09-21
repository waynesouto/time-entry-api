package user

import (
	"context"
	"errors"
	"testing"

	"github.com/waynesouto/chronos/internal/shared/apperror"
	"gorm.io/gorm"
)

type stubUserRepository struct {
	createErr   error
	findByErr   error
	createdUser *User
}

func (s *stubUserRepository) Create(ctx context.Context, u *User) error {
	s.createdUser = u
	return s.createErr
}

func (s *stubUserRepository) FindByID(ctx context.Context, id uint) (*User, error) {
	if s.findByErr != nil {
		return nil, s.findByErr
	}
	return &User{ID: id, Name: "Jane", Email: "jane@example.com"}, nil
}
func (s *stubUserRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	if s.findByErr != nil {
		return nil, s.findByErr
	}
	return &User{ID: 1, Name: "Jane", Email: email}, nil
}

func (s *stubUserRepository) FindAll(ctx context.Context) ([]User, error) {
	return []User{{ID: 1, Name: "Jane", Email: "jane@example.com"}}, nil
}

func TestCreateUserRejectsInvalidEmail(t *testing.T) {
	repo := &stubUserRepository{}
	svc := NewService(repo)

	_, err := svc.CreateUser(context.Background(), CreateUserInput{
		Name:  "Jane",
		Email: "invalid-email",
	})
	if err == nil {
		t.Fatal("expected validation error")
	}

	var appErr *apperror.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected AppError, got %T", err)
	}
	if appErr.StatusCode != 400 {
		t.Fatalf("expected 400, got %d", appErr.StatusCode)
	}
}

func TestFindByIDMapsNotFound(t *testing.T) {
	repo := &stubUserRepository{findByErr: gorm.ErrRecordNotFound}
	svc := NewService(repo)

	_, err := svc.FindByID(context.Background(), 99)
	if err == nil {
		t.Fatal("expected not found error")
	}

	var appErr *apperror.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected AppError, got %T", err)
	}
	if appErr.StatusCode != 404 {
		t.Fatalf("expected 404, got %d", appErr.StatusCode)
	}
}

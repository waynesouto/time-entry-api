package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/application/user"
	"github.com/waynesouto/time-entry-api/internal/shared/apperror"
	"github.com/waynesouto/time-entry-api/internal/shared/dto"
	"golang.org/x/crypto/bcrypt"
)

type authRepositoryFake struct {
	storedUser       *user.User
	findByEmailErr   error
	createErr        error
	findByEmailCalls int
	createCalls      int
}

func (f *authRepositoryFake) Create(_ context.Context, u *user.User) error {
	f.createCalls++
	if f.createErr != nil {
		return f.createErr
	}
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	f.storedUser = u
	return nil
}

func (*authRepositoryFake) Update(context.Context, uuid.UUID, user.UpdateFields) (*user.User, error) {
	return nil, nil
}

func (*authRepositoryFake) FindByID(context.Context, uuid.UUID) (*user.User, error) {
	return nil, user.ErrNotFound
}

func (f *authRepositoryFake) FindByEmail(_ context.Context, email string) (*user.User, error) {
	f.findByEmailCalls++
	if f.findByEmailErr != nil {
		return nil, f.findByEmailErr
	}
	if f.storedUser == nil || f.storedUser.Email != email {
		return nil, user.ErrNotFound
	}
	return f.storedUser, nil
}

func (*authRepositoryFake) List(context.Context, user.ListUsersInput) (dto.Page[user.User], error) {
	return dto.Page[user.User]{}, nil
}

func (*authRepositoryFake) Delete(context.Context, uuid.UUID) error { return nil }

func requireAppStatus(t *testing.T, err error, want int) {
	t.Helper()
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("error = %v, want AppError with status %d", err, want)
	}
	if appErr.StatusCode != want {
		t.Fatalf("status = %d, want %d", appErr.StatusCode, want)
	}
}

func TestRegisterAndLoginHashPasswordAndIssueJWT(t *testing.T) {
	const secret = "test-jwt-secret"
	repo := &authRepositoryFake{}
	service := NewService(repo, secret)
	input := RegisterUserInput{Name: "Ada Lovelace", Email: "ada@example.com", Password: "strong-password"}

	registered, err := service.Register(context.Background(), input)
	if err != nil {
		t.Fatalf("Register returned error: %v", err)
	}
	if registered.AccessToken == "" || repo.storedUser == nil {
		t.Fatal("expected a stored user and access token")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(repo.storedUser.PasswordHash), []byte(input.Password)); err != nil {
		t.Fatal("stored password is not a valid bcrypt hash")
	}
	if repo.storedUser.PasswordHash == input.Password {
		t.Fatal("password was stored in plain text")
	}
	assertTokenUser(t, registered.AccessToken, secret, repo.storedUser.ID)

	loggedIn, err := service.Login(context.Background(), LoginUserInput{
		Email: input.Email, Password: input.Password,
	})
	if err != nil {
		t.Fatalf("Login returned error: %v", err)
	}
	assertTokenUser(t, loggedIn.AccessToken, secret, repo.storedUser.ID)
	if repo.createCalls != 1 {
		t.Fatalf("Create calls = %d, want 1", repo.createCalls)
	}
}

func TestRegisterRejectsInvalidOrConflictingUsers(t *testing.T) {
	tests := []struct {
		name       string
		input      RegisterUserInput
		repo       *authRepositoryFake
		wantStatus int
	}{
		{
			name:       "invalid input",
			input:      RegisterUserInput{Name: "A", Email: "not-an-email", Password: "short"},
			repo:       &authRepositoryFake{},
			wantStatus: 400,
		},
		{
			name:       "email already exists",
			input:      RegisterUserInput{Name: "Ada", Email: "ada@example.com", Password: "password"},
			repo:       &authRepositoryFake{storedUser: &user.User{Email: "ada@example.com"}},
			wantStatus: 409,
		},
		{
			name:       "email lookup fails",
			input:      RegisterUserInput{Name: "Ada", Email: "ada@example.com", Password: "password"},
			repo:       &authRepositoryFake{findByEmailErr: errors.New("database unavailable")},
			wantStatus: 500,
		},
		{
			name:       "repository reports duplicate email",
			input:      RegisterUserInput{Name: "Ada", Email: "ada@example.com", Password: "password"},
			repo:       &authRepositoryFake{createErr: user.ErrEmailAlreadyInUse},
			wantStatus: 409,
		},
		{
			name:       "repository create fails",
			input:      RegisterUserInput{Name: "Ada", Email: "ada@example.com", Password: "password"},
			repo:       &authRepositoryFake{createErr: errors.New("database unavailable")},
			wantStatus: 500,
		},
		{
			name:       "bcrypt rejects passwords longer than its limit",
			input:      RegisterUserInput{Name: "Ada", Email: "ada@example.com", Password: strings.Repeat("x", 73)},
			repo:       &authRepositoryFake{},
			wantStatus: 500,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewService(tt.repo, "test-secret")
			_, err := service.Register(context.Background(), tt.input)
			requireAppStatus(t, err, tt.wantStatus)
			if tt.repo.createCalls > 0 && tt.wantStatus != 500 && tt.wantStatus != 409 {
				t.Fatal("unexpected repository create call")
			}
		})
	}
}

func TestLoginRejectsInvalidCredentials(t *testing.T) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("correct-password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		input      LoginUserInput
		repo       *authRepositoryFake
		wantStatus int
	}{
		{
			name:       "invalid input",
			input:      LoginUserInput{Email: "bad-email", Password: "short"},
			repo:       &authRepositoryFake{},
			wantStatus: 400,
		},
		{
			name:       "user not found",
			input:      LoginUserInput{Email: "ada@example.com", Password: "correct-password"},
			repo:       &authRepositoryFake{},
			wantStatus: 401,
		},
		{
			name:  "password does not match",
			input: LoginUserInput{Email: "ada@example.com", Password: "wrong-password"},
			repo: &authRepositoryFake{storedUser: &user.User{
				Email: "ada@example.com", PasswordHash: string(passwordHash),
			}},
			wantStatus: 401,
		},
		{
			name:       "repository lookup fails",
			input:      LoginUserInput{Email: "ada@example.com", Password: "correct-password"},
			repo:       &authRepositoryFake{findByEmailErr: errors.New("database unavailable")},
			wantStatus: 401,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewService(tt.repo, "test-secret")
			_, err := service.Login(context.Background(), tt.input)
			requireAppStatus(t, err, tt.wantStatus)
		})
	}
}

func assertTokenUser(t *testing.T, tokenString, secret string, userID uuid.UUID) {
	t.Helper()
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			t.Fatalf("unexpected JWT signing method %T", token.Method)
		}
		return []byte(secret), nil
	})
	if err != nil {
		t.Fatalf("parse JWT: %v", err)
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		t.Fatalf("JWT claims have type %T", token.Claims)
	}
	if got := claims["userID"]; got != userID.String() {
		t.Fatalf("JWT userID = %v, want %s", got, userID)
	}
	expiresAt, ok := claims["exp"].(float64)
	if !ok || time.Unix(int64(expiresAt), 0).Before(time.Now()) {
		t.Fatal("JWT expiration is missing or already expired")
	}
}

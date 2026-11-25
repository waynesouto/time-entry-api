package user

import (
	"context"

	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/shared/dto"
)

type Repository interface {
	Create(ctx context.Context, u *User) error
	Update(ctx context.Context, id uuid.UUID, fields UpdateFields) (*User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*User, error)
	FindByEmail(ctx context.Context, email string) (*User, error)
	List(ctx context.Context, input ListUsersInput) (dto.Page[User], error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type Service interface {
	Create(ctx context.Context, input CreateUserInput) (*User, error)
	Update(ctx context.Context, id uuid.UUID, input UpdateUserInput) (*User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*User, error)
	List(ctx context.Context, input ListUsersInput) (dto.Page[User], error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type UpdateFields struct {
	Name         *string
	DailyMinutes *int
}

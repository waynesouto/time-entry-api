package auth

import "context"

type Service interface {
	Register(ctx context.Context, input RegisterUserInput) (*RegisterUserResult, error)
	Login(ctx context.Context, input LoginUserInput) (*LoginUserResult, error)
}

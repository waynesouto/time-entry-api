package user

import "errors"

var (
	ErrNotFound          = errors.New("user not found")
	ErrEmailAlreadyInUse = errors.New("email already in use")
)

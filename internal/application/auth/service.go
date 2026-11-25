package auth

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/application/user"
	"github.com/waynesouto/time-entry-api/internal/shared/apperror"
	"github.com/waynesouto/time-entry-api/internal/shared/validation"
	"golang.org/x/crypto/bcrypt"
)

type ServiceImpl struct {
	userRepository user.Repository
	JWTSecret      string
}

func NewService(userRepository user.Repository, JWTSecret string) *ServiceImpl {
	return &ServiceImpl{userRepository: userRepository, JWTSecret: JWTSecret}
}

func (s *ServiceImpl) Register(ctx context.Context, input RegisterUserInput) (*RegisterUserResult, error) {
	if err := validation.Validate.Struct(input); err != nil {
		return nil, apperror.BadRequest(err.Error())
	}

	existing, err := s.userRepository.FindByEmail(ctx, input.Email)
	if err == nil && existing != nil {
		return nil, apperror.Conflict("email already in use")
	}
	if err != nil && !errors.Is(err, user.ErrNotFound) {
		return nil, apperror.Internal("failed to check user email", err)
	}

	hash, err := hashPassword(input.Password)
	if err != nil {
		return nil, apperror.Internal("failed to hash password", err)
	}

	u := &user.User{
		Name:         input.Name,
		Email:        input.Email,
		PasswordHash: hash,
	}
	if err := s.userRepository.Create(ctx, u); err != nil {
		if errors.Is(err, user.ErrEmailAlreadyInUse) {
			return nil, apperror.Conflict("email already in use")
		}

		return nil, apperror.Internal("failed to create user", err)
	}

	token, err := s.generateToken(u.ID)
	if err != nil {
		return nil, apperror.Internal("failed to create JWT token", err)
	}

	return &RegisterUserResult{AccessToken: token}, nil
}

func (s *ServiceImpl) Login(ctx context.Context, input LoginUserInput) (*LoginUserResult, error) {
	if err := validation.Validate.Struct(input); err != nil {
		return nil, apperror.BadRequest(err.Error())
	}

	user, err := s.userRepository.FindByEmail(ctx, input.Email)
	if err != nil {
		return nil, apperror.Unauthorized("unauthorized")
	}

	if matches := checkPasswordHash(input.Password, user.PasswordHash); !matches {
		return nil, apperror.Unauthorized("unauthorized")
	}

	token, err := s.generateToken(user.ID)
	if err != nil {
		return nil, apperror.Internal("failed to create JWT token", err)
	}

	return &LoginUserResult{AccessToken: token}, nil
}

func (s *ServiceImpl) generateToken(id uuid.UUID) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"userID": id.String(),
		"exp":    time.Now().Add(time.Hour * 24).Unix(),
	})
	return token.SignedString([]byte(s.JWTSecret))
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	return string(bytes), err
}

func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

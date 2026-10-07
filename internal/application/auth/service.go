package auth

import (
	"context"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/waynesouto/chronos/internal/application/user"
	"github.com/waynesouto/chronos/internal/shared/apperror"
	"golang.org/x/crypto/bcrypt"
)

var validate = validator.New()

type ServiceImpl struct {
	userRepository user.Repository
	jwtSecret      string
}

func NewService(userRepository user.Repository, jwtSecret string) *ServiceImpl {
	return &ServiceImpl{userRepository: userRepository, jwtSecret: jwtSecret}
}

func (s *ServiceImpl) Register(ctx context.Context, input RegisterUserInput) (*RegisterUserResult, error) {
	if err := validate.Struct(input); err != nil {
		return nil, apperror.BadRequest(err.Error())
	}

	exists, _ := s.userRepository.FindByEmail(ctx, input.Email)
	if exists != nil {
		return nil, apperror.Conflict("email already in use")
	}

	hash, err := hashPassword(input.Password)
	if err != nil {
		return nil, apperror.Internal("failed to hash password")
	}

	u := &user.User{
		Name:         input.Name,
		Email:        input.Email,
		PasswordHash: hash,
	}
	if err := s.userRepository.Create(ctx, u); err != nil {
		return nil, apperror.Internal("failed to create user")
	}

	token, err := s.generateToken(u.ID)
	if err != nil {
		return nil, apperror.Internal("failed to create JWT token")
	}

	return &RegisterUserResult{AccessToken: token}, nil
}

func (s *ServiceImpl) Login(ctx context.Context, input LoginUserInput) (*LoginUserResult, error) {
	if err := validate.Struct(input); err != nil {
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
		return nil, apperror.Internal("failed to create JWT token")
	}

	return &LoginUserResult{AccessToken: token}, nil
}

func (s *ServiceImpl) generateToken(id uuid.UUID) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"userID": id.String(),
		"exp":    time.Now().Add(time.Hour * 24).Unix(),
	})
	return token.SignedString([]byte(s.jwtSecret))
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	return string(bytes), err
}

func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

type RegisterUserInput struct {
	Name     string `json:"name" validate:"required,min=2"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}
type RegisterUserResult struct {
	AccessToken string `json:"accessToken"`
}

type LoginUserInput struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}
type LoginUserResult struct {
	AccessToken string `json:"accessToken"`
}

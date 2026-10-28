package postgres

import (
	"context"
	"errors"
	"log"

	"github.com/google/uuid"
	"github.com/waynesouto/chronos/internal/application/user"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, u *user.User) error {
	err := r.db.WithContext(ctx).Create(u).Error
	return r.mapErrors(err)
}

func (r *UserRepository) Update(
	ctx context.Context,
	id uuid.UUID,
	fields user.UpdateFields,
) (*user.User, error) {
	var u user.User

	res := r.db.WithContext(ctx).
		Model(&u).
		Clauses(clause.Returning{}).
		Where("id = ?", id).
		Updates(fields)

	if res.Error != nil {
		return nil, r.mapErrors(res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, user.ErrNotFound
	}

	return &u, nil
}

func (r *UserRepository) FindByID(ctx context.Context, id uuid.UUID) (*user.User, error) {
	var u user.User
	if err := r.db.WithContext(ctx).First(&u, id).Error; err != nil {
		return nil, r.mapErrors(err)
	}
	return &u, nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	var u user.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&u).Error; err != nil {
		return nil, r.mapErrors(err)
	}
	return &u, nil
}

func (r *UserRepository) FindAll(ctx context.Context) ([]user.User, error) {
	var users []user.User
	if err := r.db.WithContext(ctx).Find(&users).Error; err != nil {
		return nil, r.mapErrors(err)
	}
	return users, nil
}

func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	var u user.User
	err := r.db.WithContext(ctx).Delete(&u, "id = ?", id).Error
	return r.mapErrors(err)
}

func (r *UserRepository) mapErrors(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return user.ErrNotFound
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return user.ErrEmailAlreadyInUse
	}

	log.Println(err.Error())

	return err
}

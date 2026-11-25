package postgres

import (
	"context"
	"errors"
	"log"

	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/application/user"
	"github.com/waynesouto/time-entry-api/internal/shared/dto"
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
	err := gorm.G[user.User](r.db).Create(ctx, u)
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
	user, err := gorm.G[user.User](r.db).Where("id = ?", id).First(ctx)
	if err != nil {
		return nil, r.mapErrors(err)
	}
	return &user, nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	user, err := gorm.G[user.User](r.db).Where("email = ?", email).First(ctx)
	if err != nil {
		return nil, r.mapErrors(err)
	}
	return &user, nil
}

func (r *UserRepository) List(ctx context.Context, input user.ListUsersInput) (dto.Page[user.User], error) {
	query := gorm.G[user.User](r.db).Where("")
	if input.Name != nil {
		query = query.Where("name ILIKE ?", Like(*input.Name))
	}

	return PaginatedQuery(ctx, query, input.Paginator)
}

func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	rows, err := gorm.G[user.User](r.db).Where("id = ?", id).Delete(ctx)
	if rows == 0 {
		return user.ErrNotFound
	}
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

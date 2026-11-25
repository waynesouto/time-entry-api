package postgres

import (
	"context"
	"errors"
	"log"

	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/application/permission"
	"github.com/waynesouto/time-entry-api/internal/application/project"
	"github.com/waynesouto/time-entry-api/internal/shared/dto"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ProjectRepository struct {
	db *gorm.DB
}

func NewProjectRepository(db *gorm.DB) *ProjectRepository {
	return &ProjectRepository{db: db}
}

func (r *ProjectRepository) Create(ctx context.Context, p *project.Project) error {
	err := gorm.G[project.Project](r.db).Create(ctx, p)
	return r.mapErrors(err)
}

func (r *ProjectRepository) Update(
	ctx context.Context,
	id uuid.UUID,
	fields project.UpdateFields,
) (*project.Project, error) {
	var p project.Project

	res := r.db.WithContext(ctx).
		Model(&p).
		Clauses(clause.Returning{}).
		Where("id = ?", id).
		Updates(fields)

	if res.Error != nil {
		return nil, r.mapErrors(res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, project.ErrNotFound
	}

	return &p, nil
}

func (r *ProjectRepository) FindByID(ctx context.Context, id uuid.UUID) (*project.Project, error) {
	project, err := gorm.G[project.Project](r.db).Where("id = ?", id).First(ctx)
	if err != nil {
		return nil, r.mapErrors(err)
	}
	return &project, nil
}

func (r *ProjectRepository) FindByUserAndPermission(
	ctx context.Context,
	userID uuid.UUID,
	p permission.Permission,
) ([]project.Project, error) {
	projects, err := gorm.G[project.Project](r.db).
		Where("is_active = ?", true).
		Where("id IN (?)",
			gorm.G[permission.UserPermission](r.db).
				Select("project_id").
				Where("user_id = ?", userID).
				Where("permission = ?", p).
				Where("project_id IS NOT NULL"),
		).
		Find(ctx)
	if err != nil {
		return nil, r.mapErrors(err)
	}
	return projects, nil
}

func (r *ProjectRepository) FindExistingIDs(ctx context.Context, ids uuid.UUIDs) (uuid.UUIDs, error) {
	var found []uuid.UUID
	err := r.db.WithContext(ctx).
		Model(&project.Project{}).
		Where("id IN ?", ids).
		Pluck("id", &found).Error
	if err != nil {
		return nil, r.mapErrors(err)
	}
	return found, nil
}

func (r *ProjectRepository) List(ctx context.Context, input project.ListProjectsInput) (dto.Page[project.Project], error) {
	query := gorm.G[project.Project](r.db).Where("")
	if input.Name != nil {
		query = query.Where("name ILIKE ?", Like(*input.Name))
	}
	return PaginatedQuery(ctx, query, input.Paginator)
}

func (r *ProjectRepository) Delete(ctx context.Context, id uuid.UUID) error {
	rows, err := gorm.G[project.Project](r.db).Where("id = ?", id).Delete(ctx)
	if rows == 0 {
		return project.ErrNotFound
	}
	return r.mapErrors(err)
}

func (r *ProjectRepository) mapErrors(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return project.ErrNotFound
	}

	log.Println(err.Error())

	return err
}

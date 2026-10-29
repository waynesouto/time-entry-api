package postgres

import (
	"context"
	"errors"
	"log"

	"github.com/google/uuid"
	"github.com/waynesouto/chronos/internal/application/project"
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

func (r *ProjectRepository) FindAll(ctx context.Context) ([]project.Project, error) {
	projects, err := gorm.G[project.Project](r.db).Find(ctx)
	if err != nil {
		return nil, r.mapErrors(err)
	}
	return projects, nil
}

func (r *ProjectRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := gorm.G[project.Project](r.db).Where("id = ?", id).Delete(ctx)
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

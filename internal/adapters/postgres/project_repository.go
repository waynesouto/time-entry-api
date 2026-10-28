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
	err := r.db.WithContext(ctx).Create(p).Error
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
	var p project.Project
	if err := r.db.WithContext(ctx).First(&p, id).Error; err != nil {
		return nil, r.mapErrors(err)
	}
	return &p, nil
}

func (r *ProjectRepository) FindAll(ctx context.Context) ([]project.Project, error) {
	var projects []project.Project
	if err := r.db.WithContext(ctx).Find(&projects).Error; err != nil {
		return nil, r.mapErrors(err)
	}
	return projects, nil
}

func (r *ProjectRepository) Delete(ctx context.Context, id uuid.UUID) error {
	var p project.Project
	err := r.db.WithContext(ctx).Delete(&p, "id = ?", id).Error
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

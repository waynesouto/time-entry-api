package postgres

import (
	"context"
	"errors"
	"log"

	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/application/clock"
	"github.com/waynesouto/time-entry-api/internal/shared/date"
	"gorm.io/gorm"
)

type TimeEntryRepository struct {
	db *gorm.DB
}

func NewTimeEntryRepository(db *gorm.DB) *TimeEntryRepository {
	return &TimeEntryRepository{db: db}
}

func (r *TimeEntryRepository) Create(ctx context.Context, t *clock.TimeEntry) error {
	err := gorm.G[clock.TimeEntry](r.db).Create(ctx, t)
	return r.mapErrors(err)
}

func (r *TimeEntryRepository) SumMinutesByDay(ctx context.Context, userID uuid.UUID, d date.Date) (int, error) {
	var total int64

	err := r.db.WithContext(ctx).
		Model(&clock.TimeEntry{}).
		Select("COALESCE(SUM(minutes), 0)").
		Where("work_date = ?", d).
		Where("user_id = ?", userID).
		Scan(&total).Error

	if err != nil {
		return 0, r.mapErrors(err)
	}

	return int(total), nil
}

func (r *TimeEntryRepository) FindByUserID(
	ctx context.Context,
	userID uuid.UUID,
	input clock.FindByUserIDTimeEntriesInput,
) ([]clock.TimeEntry, error) {
	query := gorm.G[clock.TimeEntry](r.db).
		Where("user_id = ?", userID).
		Where("work_date BETWEEN ? AND ?", input.From, input.To)

	if input.ProjectID != nil {
		query = query.Where("project_id = ?", *input.ProjectID)
	}

	return query.Find(ctx)
}

func (r *TimeEntryRepository) mapErrors(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return clock.ErrNotFound
	}

	log.Println(err.Error())

	return err
}

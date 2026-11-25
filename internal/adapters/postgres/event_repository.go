package postgres

import (
	"context"
	"errors"
	"log"

	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/application/event"
	"github.com/waynesouto/time-entry-api/internal/shared/date"
	"github.com/waynesouto/time-entry-api/internal/shared/dto"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type EventRepository struct {
	db *gorm.DB
}

func NewEventRepository(db *gorm.DB) *EventRepository {
	return &EventRepository{db: db}
}

func (r *EventRepository) Create(ctx context.Context, e *event.Event) error {
	err := gorm.G[event.Event](r.db).Create(ctx, e)
	return r.mapErrors(err)
}

func (r *EventRepository) Update(
	ctx context.Context,
	id uuid.UUID,
	fields event.UpdateFields,
) (*event.Event, error) {
	var e event.Event

	res := r.db.WithContext(ctx).
		Model(&e).
		Clauses(clause.Returning{}).
		Where("id = ?", id).
		Updates(fields)

	if res.Error != nil {
		return nil, r.mapErrors(res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, event.ErrNotFound
	}

	return &e, nil
}

func (r *EventRepository) FindByID(ctx context.Context, id uuid.UUID) (*event.Event, error) {
	event, err := gorm.G[event.Event](r.db).Where("id = ?", id).First(ctx)
	if err != nil {
		return nil, r.mapErrors(err)
	}
	return &event, nil
}

func (r *EventRepository) FindBlocking(ctx context.Context, userID uuid.UUID, d date.Date) (*event.Event, error) {
	evs, err := gorm.G[event.Event](r.db).
		Where("start_date <= ? AND end_date >= ?", d, d).
		Where("user_id IS NULL OR user_id = ?", userID).
		Limit(1).
		Find(ctx)
	if err != nil {
		return nil, r.mapErrors(err)
	}
	if len(evs) == 0 {
		return nil, nil
	}

	return &evs[0], nil
}

func (r *EventRepository) List(ctx context.Context, input event.ListEventsInput) (dto.Page[event.Event], error) {
	query := gorm.G[event.Event](r.db).Where("")
	if input.Name != nil {
		query = query.Where("name ILIKE ?", Like(*input.Name))
	}
	if input.Type != nil {
		query = query.Where("type = ?", input.Type)
	}
	switch {
	case input.StartDate != nil && input.EndDate != nil:
		query = query.Where("start_date >= ? AND end_date <= ?", input.StartDate, input.EndDate)
	case input.StartDate != nil:
		query = query.Where("start_date >= ?", input.StartDate)

	case input.EndDate != nil:
		query = query.Where("end_date <= ?", input.EndDate)
	}
	return PaginatedQuery(ctx, query, input.Paginator)
}

func (r *EventRepository) Delete(ctx context.Context, id uuid.UUID) error {
	rows, err := gorm.G[event.Event](r.db).Where("id = ?", id).Delete(ctx)
	if rows == 0 {
		return event.ErrNotFound
	}
	return r.mapErrors(err)
}

func (r *EventRepository) mapErrors(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return event.ErrNotFound
	}

	log.Println(err.Error())

	return err
}

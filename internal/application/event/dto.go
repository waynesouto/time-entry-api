package event

import (
	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/shared/date"
	"github.com/waynesouto/time-entry-api/internal/shared/dto"
)

type CreateEventInput struct {
	Name      string     `json:"name" validate:"required,min=2"`
	Type      Type       `json:"type" validate:"required,min=2"`
	StartDate date.Date  `json:"startDate" validate:"required" swaggertype:"string" format:"date"`
	EndDate   date.Date  `json:"endDate" validate:"required" swaggertype:"string" format:"date"`
	UserID    *uuid.UUID `json:"userId" swaggertype:"string" format:"uuid"`
}

type UpdateEventInput struct {
	Name      *string    `json:"name" validate:"omitempty,min=2"`
	StartDate *date.Date `json:"startDate" swaggertype:"string" format:"date"`
	EndDate   *date.Date `json:"endDate" swaggertype:"string" format:"date"`
}

type ListEventsInput struct {
	dto.Paginator
	Name      *string    `form:"name" validate:"omitempty,notblank"`
	Type      *Type      `form:"type" validate:"omitempty,notblank"`
	StartDate *date.Date `form:"startDate" validate:"omitempty"`
	EndDate   *date.Date `form:"endDate" validate:"omitempty"`
}

func (i UpdateEventInput) isEmpty() bool {
	return i.Name == nil && i.StartDate == nil && i.EndDate == nil
}

func (i UpdateEventInput) Fields() UpdateFields {
	return UpdateFields{
		Name:      i.Name,
		StartDate: i.StartDate,
		EndDate:   i.EndDate,
	}
}

package clock

import (
	"github.com/waynesouto/time-entry-api/internal/shared/date"
	"github.com/waynesouto/time-entry-api/internal/shared/dto"
)

type CreateTimeEntryInput struct {
	WorkDate date.Date `json:"workDate" validate:"required" swaggertype:"string" format:"date"`
	Minutes  int       `json:"minutes" validate:"required,min=1,max=1440"`
	Note     *string   `json:"note" validate:"omitempty,notblank"`
}

type FindByUserIDTimeEntriesInput struct {
	ProjectID *dto.UUIDParam `form:"projectId"`
	From      date.Date      `form:"from" validate:"required" swaggertype:"string" format:"date"`
	To        date.Date      `form:"to" validate:"required" swaggertype:"string" format:"date"`
}

package clock

import (
	"github.com/waynesouto/chronos/internal/shared/date"
	"github.com/waynesouto/chronos/internal/shared/dto"
)

type CreateTimeEntryInput struct {
	WorkDate date.Date `json:"workDate" validate:"required"`
	Minutes  int       `json:"minutes" validate:"required,min=1,max=1440"`
	Note     *string   `json:"note" validate:"omitempty,notblank"`
}

type FindByUserIDTimeEntriesInput struct {
	ProjectID *dto.UUIDParam `form:"projectId"`
	From      date.Date      `form:"from" validate:"required"`
	To        date.Date      `form:"to" validate:"required"`
}

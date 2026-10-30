package clock

import (
	"github.com/waynesouto/chronos/internal/shared/date"
)

type CreateTimeEntryInput struct {
	WorkDate date.Date `json:"workDate" validate:"required"`
	Minutes  int       `json:"minutes" validate:"required,min=1,max=1440"`
	Note     *string   `json:"note" validate:"omitempty,notblank"`
}

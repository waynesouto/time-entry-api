package clock

import (
	"time"

	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/shared/date"
)

type TimeEntry struct {
	ID        uuid.UUID `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id" swaggertype:"string" format:"uuid"`
	UserID    uuid.UUID `gorm:"type:uuid;not null" json:"userId" swaggertype:"string" format:"uuid"`
	ProjectID uuid.UUID `gorm:"type:uuid;not null" json:"projectId" swaggertype:"string" format:"uuid"`
	WorkDate  date.Date `gorm:"type:date;not null" json:"workDate" swaggertype:"string" format:"date"`
	Minutes   int       `gorm:"not null" json:"minutes"`
	Note      *string   `json:"note"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

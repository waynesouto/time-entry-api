package clock

import (
	"time"

	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/shared/date"
)

type TimeEntry struct {
	ID        uuid.UUID `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	UserID    uuid.UUID `gorm:"type:uuid;not null" json:"userId"`
	ProjectID uuid.UUID `gorm:"type:uuid;not null" json:"projectId"`
	WorkDate  date.Date `gorm:"type:date;not null" json:"workDate"`
	Minutes   int       `gorm:"not null" json:"minutes"`
	Note      *string   `json:"note"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

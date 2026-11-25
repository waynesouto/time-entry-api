package event

import (
	"time"

	"github.com/google/uuid"
	"github.com/waynesouto/time-entry-api/internal/shared/date"
)

type Event struct {
	ID        uuid.UUID  `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id" swaggertype:"string" format:"uuid"`
	Name      string     `gorm:"not null" json:"name"`
	Type      Type       `gorm:"type:event_type;not null" json:"type"`
	StartDate date.Date  `gorm:"type:date;not null" json:"startDate" swaggertype:"string" format:"date"`
	EndDate   date.Date  `gorm:"type:date;not null" json:"endDate" swaggertype:"string" format:"date"`
	UserID    *uuid.UUID `gorm:"type:uuid" json:"userId" swaggertype:"string" format:"uuid"`
	CreatedAt time.Time  `gorm:"not null" json:"createdAt"`
	UpdatedAt time.Time  `gorm:"not null" json:"updatedAt"`
}

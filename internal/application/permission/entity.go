package permission

import (
	"time"

	"github.com/google/uuid"
)

type UserPermission struct {
	ID         uuid.UUID `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id" swaggertype:"string" format:"uuid"`
	UserID     uuid.UUID `gorm:"type:uuid;not null" swaggertype:"string" format:"uuid"`
	Permission Permission
	ProjectID  *uuid.UUID `gorm:"type:uuid" json:"projectId" swaggertype:"string" format:"uuid"`
	CreatedAt  time.Time
}

func (up UserPermission) Key() string {
	return Grant{Permission: up.Permission, ProjectID: up.ProjectID}.Key()
}

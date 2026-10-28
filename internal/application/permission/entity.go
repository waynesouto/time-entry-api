package permission

import (
	"time"

	"github.com/google/uuid"
)

type UserPermission struct {
	ID         uuid.UUID `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	UserID     uuid.UUID `gorm:"type:uuid;not null"`
	Permission Permission
	ProjectID  *uuid.UUID `gorm:"type:uuid" json:"projectId"`
	CreatedAt  time.Time
}

func (up UserPermission) Key() string {
	return Grant{Permission: up.Permission, ProjectID: up.ProjectID}.Key()
}

package permission

import (
	"errors"

	"github.com/google/uuid"
)

type SetUserPermissionsInput struct {
	Permissions []Grant `json:"permissions" validate:"required,dive"`
}

type Grant struct {
	Permission Permission `json:"permission" validate:"required"`
	ProjectID  *uuid.UUID `json:"projectId" swaggertype:"string" format:"uuid"`
}

func (g Grant) Validate() error {
	if !g.Permission.IsValid() {
		return errors.New("unknown permission: " + string(g.Permission))
	}

	if g.Permission.RequiresResource() {
		if g.ProjectID == nil {
			return errors.New("permission " + string(g.Permission) + " requires a valid project ID")
		}
	} else {
		if g.ProjectID != nil {
			return errors.New("permission " + string(g.Permission) + " must not have a project ID (it is global)")
		}
	}

	return nil
}

func (g Grant) Key() string {
	if g.ProjectID == nil {
		return string(g.Permission) + "|"
	}
	return string(g.Permission) + "|" + g.ProjectID.String()
}

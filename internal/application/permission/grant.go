package permission

import (
	"errors"

	"github.com/google/uuid"
)

type Grant struct {
	Permission Permission `json:"permission" validate:"required"`
	ResourceID *uuid.UUID `json:"resourceId"`
}

func (g Grant) Validate() error {
	if !g.Permission.IsValid() {
		return errors.New("unknown permission: " + string(g.Permission))
	}

	if g.Permission.RequiresResource() {
		if g.ResourceID == nil {
			return errors.New("permission " + string(g.Permission) + " requires a valid resource ID")
		}
	} else {
		if g.ResourceID != nil {
			return errors.New("permission " + string(g.Permission) + " must not have a resource ID (it is global)")
		}
	}

	return nil
}

func (g Grant) Key() string {
	if g.ResourceID == nil {
		return string(g.Permission) + "|"
	}
	return string(g.Permission) + "|" + g.ResourceID.String()
}

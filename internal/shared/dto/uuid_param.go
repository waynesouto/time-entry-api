package dto

import (
	"fmt"

	"github.com/google/uuid"
)

type UUIDParam uuid.UUID

func (u *UUIDParam) UnmarshalParam(s string) error {
	id, err := uuid.Parse(s)
	if err != nil {
		return fmt.Errorf("invalid uuid")
	}
	*u = UUIDParam(id)
	return nil
}

func (u UUIDParam) UUID() uuid.UUID { return uuid.UUID(u) }

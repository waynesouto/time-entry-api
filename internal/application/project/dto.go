package project

import "github.com/waynesouto/time-entry-api/internal/shared/dto"

type CreateProjectInput struct {
	Name string `json:"name" validate:"required,min=2"`
}

type UpdateProjectInput struct {
	Name     *string `json:"name" validate:"omitempty,min=2"`
	IsActive *bool   `json:"isActive"`
}

type ListProjectsInput struct {
	dto.Paginator
	Name *string `form:"name" validate:"omitempty,notblank"`
}

func (i UpdateProjectInput) isEmpty() bool {
	return i.Name == nil && i.IsActive == nil
}

func (i UpdateProjectInput) Fields() UpdateFields {
	return UpdateFields{
		Name:     i.Name,
		IsActive: i.IsActive,
	}
}

package project

type CreateProjectInput struct {
	Name string `json:"name" validate:"required,min=2"`
}

type UpdateProjectInput struct {
	Name     *string `json:"name" validate:"omitempty,min=2"`
	IsActive *bool   `json:"isActive"`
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

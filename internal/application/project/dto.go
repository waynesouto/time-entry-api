package project

type CreateProjectInput struct {
	Name string `json:"name" validate:"required,min=2"`
}

type UpdateProjectInput struct {
	Name *string `json:"name" validate:"omitempty,min=2"`
}

func (i UpdateProjectInput) isEmpty() bool {
	return i.Name == nil
}

func (i UpdateProjectInput) Fields() UpdateFields {
	return UpdateFields{
		Name: i.Name,
	}
}

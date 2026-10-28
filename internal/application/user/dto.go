package user

type CreateUserInput struct {
	Name  string `json:"name" validate:"required,min=2"`
	Email string `json:"email" validate:"required,email"`
}

type UpdateUserInput struct {
	Name *string `json:"name" validate:"omitempty,min=2"`
}

func (i UpdateUserInput) isEmpty() bool {
	return i.Name == nil
}

func (i UpdateUserInput) Fields() UpdateFields {
	return UpdateFields{
		Name: i.Name,
	}
}

package user

type CreateUserInput struct {
	Name  string `json:"name" validate:"required,min=2"`
	Email string `json:"email" validate:"required,email"`
}

type UpdateUserInput struct {
	Name         *string `json:"name" validate:"omitempty,min=2"`
	DailyMinutes *int    `json:"dailyMinutes" validate:"min=1"`
}

func (i UpdateUserInput) isEmpty() bool {
	return i.Name == nil && i.DailyMinutes == nil
}

func (i UpdateUserInput) Fields() UpdateFields {
	return UpdateFields{
		Name:         i.Name,
		DailyMinutes: i.DailyMinutes,
	}
}

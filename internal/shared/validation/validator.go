package validation

import "github.com/go-playground/validator/v10"

var Validate = New()

func New() *validator.Validate {
	v := validator.New()

	if err := v.RegisterValidation("notblank", notBlank); err != nil {
		panic(err)
	}

	return v
}

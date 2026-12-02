package validator

import (
	"errors"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

type FieldError struct {
	Field   string
	Message string
}

type Validator struct {
	engine *validator.Validate
}

func New() *Validator {
	engine := validator.New(validator.WithRequiredStructEnabled())

	engine.RegisterTagNameFunc(func(field reflect.StructField) string {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")

		if name == "-" {
			return ""
		}

		if name == "" {
			return field.Name
		}

		return name
	})

	engine.RegisterValidation("notblank", func(fl validator.FieldLevel) bool {
		return strings.TrimSpace(fl.Field().String()) != ""
	})

	return &Validator{
		engine: engine,
	}
}

func (v *Validator) Struct(s any) []FieldError {
	err := v.engine.Struct(s)
	if err == nil {
		return nil
	}

	var validationErrors validator.ValidationErrors
	if !errors.As(err, &validationErrors) {
		return []FieldError{
			{
				Field:   "system",
				Message: "Validation failed",
			},
		}
	}

	fields := make([]FieldError, 0, len(validationErrors))

	for _, fe := range validationErrors {
		fields = append(fields, FieldError{
			Field:   fe.Field(),
			Message: fe.Tag() + " validation failed",
		})
	}

	return fields
}

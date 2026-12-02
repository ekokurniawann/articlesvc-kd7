package validator

import (
	"errors"
	"reflect"
	"strings"

	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
)

type FieldError struct {
	Field   string
	Message string
}

type Validator struct {
	engine     *validator.Validate
	translator ut.Translator
}

func New() *Validator {
	engine := validator.New(validator.WithRequiredStructEnabled())

	english := en.New()
	uni := ut.New(english, english)
	translator, _ := uni.GetTranslator("en")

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

	_ = engine.RegisterValidation("notblank", func(fl validator.FieldLevel) bool {
		return strings.TrimSpace(fl.Field().String()) != ""
	})

	_ = engine.RegisterTranslation(
		"notblank",
		translator,
		func(ut ut.Translator) error {
			return ut.Add("notblank", "{0} is required", false)
		},
		func(ut ut.Translator, fe validator.FieldError) string {
			message, _ := ut.T("notblank", fe.Field())
			return message
		},
	)

	return &Validator{
		engine:     engine,
		translator: translator,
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
			Message: fe.Translate(v.translator),
		})
	}

	return fields
}

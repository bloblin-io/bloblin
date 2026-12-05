package validation

import (
	"reflect"
	"strings"

	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	english "github.com/go-playground/validator/v10/translations/en"
)

var validate, translations = newValidator()

// Error describes the fields that failed validation.
type Error struct {
	fields validator.ValidationErrors
	root   string
}

func (e *Error) Error() string {
	messages := make([]string, 0, len(e.fields))
	for _, field := range e.fields {
		name := strings.TrimPrefix(field.Namespace(), e.root+".")
		message := field.Translate(translations)
		if message == field.Error() {
			message = name + " is invalid"
		} else if detail, ok := strings.CutPrefix(message, field.Field()+" "); ok {
			// Keep the full JSON path when the translation uses the leaf name.
			message = name + " " + detail
		}
		messages = append(messages, message)
	}
	return strings.Join(messages, ", ")
}

// Struct applies validate tags to a struct or a pointer to one.
// Field violations return an *Error with messages that use JSON field names.
func Struct(input any) error {
	err := validate.Struct(input)
	if fields, ok := err.(validator.ValidationErrors); ok {
		return &Error{
			fields: fields,
			root:   reflect.Indirect(reflect.ValueOf(input)).Type().Name(),
		}
	}
	return err
}

func newValidator() (*validator.Validate, ut.Translator) {
	const notBlank = "notblank"

	instance := validator.New(validator.WithRequiredStructEnabled())
	instance.RegisterTagNameFunc(func(field reflect.StructField) string {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})
	if err := instance.RegisterValidation(notBlank, func(field validator.FieldLevel) bool {
		value := field.Field()
		return value.Kind() == reflect.String && strings.TrimSpace(value.String()) != ""
	}); err != nil {
		panic(err)
	}

	translator := ut.New(en.New()).GetFallback()
	if err := english.RegisterDefaultTranslations(instance, translator); err != nil {
		panic(err)
	}
	if err := instance.RegisterTranslation(notBlank, translator,
		func(t ut.Translator) error {
			return t.Add(notBlank, "{0} is required", false)
		},
		func(t ut.Translator, field validator.FieldError) string {
			message, err := t.T(notBlank, field.Field())
			if err != nil {
				return field.Error()
			}
			return message
		},
	); err != nil {
		panic(err)
	}

	return instance, translator
}

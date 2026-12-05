package validation

import (
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate = newValidator()

// Error describes the fields that failed validation.
type Error struct {
	fields validator.ValidationErrors
	root   string
}

func (e *Error) Error() string {
	messages := make([]string, 0, len(e.fields))
	for _, field := range e.fields {
		name := strings.TrimPrefix(field.Namespace(), e.root+".")
		message := name + " is invalid"
		tag := field.Tag()
		switch {
		case tag == "required" || tag == "notblank":
			message = name + " is required"
		case tag == "min" && field.Kind() == reflect.String:
			message = name + " must be at least " + field.Param() + " characters"
		case tag == "max" && field.Kind() == reflect.String:
			message = name + " must be at most " + field.Param() + " characters"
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

func newValidator() *validator.Validate {
	instance := validator.New(validator.WithRequiredStructEnabled())
	instance.RegisterTagNameFunc(func(field reflect.StructField) string {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})
	if err := instance.RegisterValidation("notblank", func(field validator.FieldLevel) bool {
		value := field.Field()
		return value.Kind() == reflect.String && strings.TrimSpace(value.String()) != ""
	}); err != nil {
		panic(err)
	}
	return instance
}

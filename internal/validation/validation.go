package validation

import (
	"reflect"
	"strings"

	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	english "github.com/go-playground/validator/v10/translations/en"
)

const notBlank = "notblank"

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
		switch field.ActualTag() {
		case notBlank, "required":
			messages = append(messages, name+" is required.")
			continue
		case "lowercase":
			messages = append(messages, name+" must be lowercase.")
			continue
		}

		message := field.Translate(translations)
		if message == field.Error() {
			message = name + " is invalid"
		} else if detail, ok := strings.CutPrefix(message, field.Field()+" "); ok {
			// Keep the full field path when the translation uses the leaf name.
			message = name + " " + detail
		}
		messages = append(messages, message+".")
	}
	return strings.Join(messages, " ")
}

// Struct applies validate tags to a struct or a pointer to one.
// Field violations return an *Error that uses display labels when defined and JSON field names otherwise.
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
	instance := validator.New(validator.WithRequiredStructEnabled())
	instance.RegisterTagNameFunc(func(field reflect.StructField) string {
		if label := field.Tag.Get("label"); label != "" {
			return label
		}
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

	return instance, translator
}

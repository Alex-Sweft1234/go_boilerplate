package validator

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"

	govalidator "github.com/go-playground/validator/v10"
)

// validate — общий экземпляр валидатора. Создание экземпляра обходится дорого,
// поэтому он хранится как синглтон на уровне пакета и переиспользуется всеми модулями.
var validate = newValidator()

func newValidator() *govalidator.Validate {
	v := govalidator.New()

	// Используем тег "label" как человекочитаемое имя поля в сообщениях об ошибках;
	// если его нет — берём имя из JSON-тега, а затем имя Go-поля.
	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		if label := field.Tag.Get("label"); label != "" {
			return label
		}

		if name := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]; name != "" && name != "-" {
			return name
		}

		return field.Name
	})

	_ = v.RegisterValidation("maxbytes", validateMaxBytes)

	return v
}

// Struct валидирует переданную структуру и возвращает одну ошибку, сообщение
// которой объединяет все ошибки валидации полей (на русском языке).
func Struct(value any) error {
	err := validate.Struct(value)
	if err == nil {
		return nil
	}

	var errs govalidator.ValidationErrors
	if !errors.As(err, &errs) {
		return err
	}

	messages := make([]string, 0, len(errs))
	for _, fieldErr := range errs {
		messages = append(messages, message(fieldErr))
	}

	return errors.New(strings.Join(messages, "; "))
}

func message(fieldErr govalidator.FieldError) string {
	switch fieldErr.Tag() {
	case "required":
		return fmt.Sprintf("Поле «%s» обязательно", fieldErr.Field())
	case "email":
		return fmt.Sprintf("Поле «%s» некорректно", fieldErr.Field())
	case "min":
		if fieldErr.Param() == "1" {
			return fmt.Sprintf("Поле «%s» обязательно", fieldErr.Field())
		}

		return fmt.Sprintf("Поле «%s» должно быть не короче %s символов", fieldErr.Field(), fieldErr.Param())
	case "max":
		return fmt.Sprintf("Поле «%s» должно быть не длиннее %s символов", fieldErr.Field(), fieldErr.Param())
	case "maxbytes":
		return fmt.Sprintf("Поле «%s» должно быть не длиннее %s байт", fieldErr.Field(), fieldErr.Param())
	default:
		return fmt.Sprintf("Поле «%s» некорректно", fieldErr.Field())
	}
}

// validateMaxBytes проверяет, что строка не длиннее заданного числа байт
// (а не рун) — это важно из-за лимита bcrypt в 72 байта на входе.
func validateMaxBytes(fl govalidator.FieldLevel) bool {
	max, err := strconv.Atoi(fl.Param())
	if err != nil {
		return false
	}

	return len(fl.Field().String()) <= max
}

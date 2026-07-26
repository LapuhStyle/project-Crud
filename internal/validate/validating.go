package validate

import (
	"errors"
	"project-crud/internal/models"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func Validate(data any) error {
	return validate.Struct(data)
}

func ValidTypeTask(typ string) (int, error) {
	typ = strings.TrimSpace(typ)

	switch typ {
	case "uppercase":
		return models.Uppercase, nil
	case "reverse_text":
		return models.ReverseText, nil
	case "count_words":
		return models.Count_words, nil
	default:
		return 0, errors.New("not valid task type")
	}
}

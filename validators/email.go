package validators

import (
	"github.com/go-playground/validator/v10"
	"regexp"
)

// Регулярное выражение для валидации email
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

var EmailsValidator validator.Func = func(fl validator.FieldLevel) bool {
	permissions, ok := fl.Field().Interface().(Permissions)
	if !ok {
		return false
	}

	for email, _ := range permissions {
		// Разрешаем "anyone" без проверки email
		if email == "anyone" {
			return true
		}
		if !emailRegex.MatchString(email) {
			return false
		}
	}
	return true
}

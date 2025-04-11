package validators

import (
	"github.com/go-playground/validator/v10"
	"regexp"
)

// 🔹 Регулярка для HEX цветов (#RRGGBB)
var hexColorRegex = regexp.MustCompile(`^([A-Fa-f0-9]{6}|[A-Fa-f0-9]{3})$`)

var HexColorValidator validator.Func = func(fl validator.FieldLevel) bool {
	color, ok := fl.Field().Interface().(string)
	if color == "" {
		return true
	}
	if !ok {
		return false
	}
	return hexColorRegex.MatchString(color)
}

package validators

import (
	"github.com/go-playground/validator/v10"
)

type Permissions map[string]string

// Permissions - кастомный тип, который представляет собой карту email → права
var validRoles = map[string]bool{
	"reader": true,
	"writer": true,
	"owner":  true,
}

var RolesValidator validator.Func = func(fl validator.FieldLevel) bool {
	permissions, ok := fl.Field().Interface().(Permissions)
	if !ok {
		return false
	}

	for _, role := range permissions {
		if !validRoles[role] {
			return false
		}
	}
	return true
}

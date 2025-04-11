package validators

import (
	"fmt"
	"github.com/go-playground/validator/v10"
	"reflect"
	"strings"
)

func CustomErrorMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "permissions":
		return fmt.Sprintf("Поле '%s' содержит неверные права доступа!", fe.Field())
	case "required":
		return fmt.Sprintf("Поле '%s' обязательно для заполнения!", fe.Field())
	case "roles":
		return fmt.Sprintf("Поле '%s' должно содержать корректную роль!", fe.Field())
	case "email":
		return fmt.Sprintf("Поле '%s: %s' должно содержать корректный email!", fe.Field(), fe.Value())
	default:
		return fmt.Sprintf("Поле '%s' не прошло валидацию!", fe.Field())
	}
}

func ResolveJSONPath(structNs string, root interface{}) string {
	path := []string{}
	current := reflect.ValueOf(root)
	parts := strings.Split(structNs, ".")

	// Удалим корень (например, RequestData)
	if len(parts) > 0 {
		parts = parts[1:]
	}

	for _, part := range parts {
		// Извлекаем имя поля и индекс, если есть
		fieldName := part
		index := ""
		if strings.Contains(part, "[") {
			bracketIdx := strings.Index(part, "[")
			fieldName = part[:bracketIdx]
			index = part[bracketIdx:]
		}

		// Переходим внутрь структуры
		if current.Kind() == reflect.Ptr {
			current = current.Elem()
		}

		var jsonName string

		if current.Kind() == reflect.Struct {
			field, ok := current.Type().FieldByName(fieldName)
			if ok {
				jsonTag := field.Tag.Get("json")
				jsonName = strings.Split(jsonTag, ",")[0]
				if jsonName == "" || jsonName == "-" {
					jsonName = toCamelCase(fieldName)
				}
				current = current.FieldByName(fieldName)
			} else {
				jsonName = toCamelCase(fieldName)
			}
		} else {
			// Не структура (например, map), просто используем camelCase
			jsonName = toCamelCase(fieldName)
		}

		path = append(path, jsonName+index)
	}

	// Заменяем [ключ] → /ключ
	jsonPath := strings.Join(path, "/")
	jsonPath = strings.ReplaceAll(jsonPath, "[", "/")
	jsonPath = strings.ReplaceAll(jsonPath, "]", "")
	return jsonPath
}

func toCamelCase(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

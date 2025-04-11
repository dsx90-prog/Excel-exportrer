package model

import (
	"encoding/json"
	"excelExporter/validators"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func init() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterValidation("emails", validators.EmailsValidator)
		v.RegisterValidation("roles", validators.RolesValidator)
	}
}

type GoogleDrive struct {
	Permissions *validators.Permissions `json:"permissions,omitempty" binding:"emails,roles"`
}

func (c *GoogleDrive) UnmarshalJSON(data []byte) error {
	type Alias GoogleDrive // Создаём временную копию структуры
	aux := &Alias{}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	// Устанавливаем значения по умолчанию, если они отсутствуют
	if aux.Permissions == nil || len(*aux.Permissions) == 0 {
		perm := make(validators.Permissions)
		perm["anyone"] = "writer"
		aux.Permissions = &perm
	}

	// Записываем изменённые данные обратно в структуру
	*c = GoogleDrive(*aux)
	return nil
}

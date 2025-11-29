package model

import (
	"encoding/json"
)

type ApiConfig struct {
	Url               string            `json:"url" validate:"required,url"`
	Method            string            `json:"method,omitempty" validate:"omitempty,oneof=GET POST"` // Default value GET
	Token             string            `json:"token,omitempty"`
	ResponseStructMap ResponseStructMap `json:"responseStructMap,omitempty"`
	RequestStructMap  RequestStructMap  `json:"requestStructMap,omitempty"`
}

func (c *ApiConfig) UnmarshalJSON(data []byte) error {
	type Alias ApiConfig // Создаём временную копию структуры
	aux := &Alias{}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	// Устанавливаем значения по умолчанию, если они отсутствуют
	if aux.Method == "" {
		aux.Method = "GET"
	}

	// Записываем изменённые данные обратно в структуру
	*c = ApiConfig(*aux)
	return nil
}

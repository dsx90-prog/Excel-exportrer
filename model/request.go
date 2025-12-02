package model

// RequestData — главная структура запроса
type RequestData struct {
	Name      string     `json:"name"`
	Structure []Sheet    `json:"structure" binding:"required,dive"`
	APIConfig *APIConfig `json:"apiConfig,omitempty"`
	Save      *Save      `json:"save,omitempty"`
}

// Sheet Листы
type Sheet struct {
	Title string          `json:"title,omitempty" binding:"required"`
	Table map[string]Cell `json:"table" binding:"required,dive"`
}

// Cell Основная структура ячейки
type Cell struct {
	Value       *string    `json:"value,omitempty"`
	ValueStyle  *Style     `json:"valueStyle,omitempty"`
	MergeColumn *int       `json:"mergeColumn,omitempty"`
	APIConfig   *ApiConfig `json:"apiConfig,omitempty"`
	FieldMap    []Field    `json:"fieldMap,omitempty" binding:"dive"`
}

// Field Поля полей организованной таблицы
type Field struct {
	Attribute  *string `json:"attribute,omitempty"`
	Title      string  `json:"title"`
	TitleStyle *Style  `json:"titleStyle,omitempty"`
	Value      *string `json:"value,omitempty"`
	ValueStyle *Style  `json:"valueStyle,omitempty"`
}

// Save Параметры сохранения
type Save struct {
	GoogleDrive *GoogleDrive `json:"googleDrive,omitempty"`
	Local       bool         `json:"local"`
}

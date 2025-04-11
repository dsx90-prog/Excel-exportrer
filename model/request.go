package model

// RequestData — главная структура запроса
type RequestData struct {
	Name      string  `json:"name"`
	Structure []Sheet `json:"structure" binding:"required,dive"`
	Save      Save    `json:"save"`
}

type Sheet struct {
	Title string          `json:"title,omitempty" binding:"required"`
	Table map[string]Cell `json:"table" binding:"required,dive"`
}

// 🔹 Основная структура ячейки
type Cell struct {
	Value       *string    `json:"value,omitempty"`
	ValueStyle  *Style     `json:"valueStyle,omitempty"`
	MergeColumn *int       `json:"mergeColumn,omitempty"`
	APIConfig   *ApiConfig `json:"apiConfig,omitempty"`
	FieldMap    []Field    `json:"fieldMap,omitempty" binding:"dive"`
}

// 🔹 Поля fieldMap (A5)
type Field struct {
	Attribute  *string `json:"attribute,omitempty"`
	Title      string  `json:"title"`
	TitleStyle *Style  `json:"titleStyle,omitempty"`
	Value      *string `json:"value,omitempty"`
	ValueStyle *Style  `json:"valueStyle,omitempty"`
}

type Save struct {
	GoogleDrive *GoogleDrive `json:"googleDrive,omitempty"`
	Local       bool         `json:"local"`
}

package model

// RequestData — главная структура запроса
type RequestData struct {
	Table map[string]interface{} `json:"table"`
}

type Data map[string]BaseFields

// RequestData структура запроса для генерации Excel
//type RequestData struct {
//	APIUrl      string                `json:"apiUrl" binding:"required"` // URL для получения данных
//	AuthToken   string                `json:"authToken,omitempty"`
//	FieldLabels map[string]FieldLabel `json:"fieldLabels" binding:"required"` // Карта перевода полей (например, "fullName": "ФИО")
//}

// Structure описывает данные в конкретной ячейке
//type Structure struct {
//	Value *Cell  `json:"value,omitempty"`
//	Table string `json:"table,omitempty"`
//}

type BaseFields interface {
	Fields() interface{}
}

type Table struct {
	FieldMap    map[string]FieldTable `json:"fieldMap"`
	MergeColumn int                   `json:"mergeColumn,omitempty"`
}

func (t Table) Fields() interface{} {
	return t
}

type ApiTable struct {
	FieldMap    map[string]FieldTable `json:"fieldMap"`
	MergeColumn int                   `json:"mergeColumn,omitempty"`
	APIUrl      string                `json:"apiUrl,omitempty"`
	AuthToken   string                `json:"authToken,omitempty"`
}

func (t ApiTable) Fields() interface{} {
	return t
}

type Cell struct {
	Value       string       `json:"value"`
	Style       *StyleParams `json:"valueStyle,omitempty"`
	MergeColumn *int         `json:"mergeColumn,omitempty"`
}

func (t Cell) Fields() interface{} {
	return t
}

//type CellTable struct {
//	Value string       `json:"value"`
//	Style *StyleParams `json:"valueStyle,omitempty"`
//}

//type Field struct {
//	Value  string       `json:"value"`
//	Params *StyleParams `json:"params,omitempty"`
//}

type FieldTable struct {
	Title       *string      `json:"title"`
	TitleParams *StyleParams `json:"titleParams,omitempty"`
	Value       *string      `json:"value,omitempty"`
	ValueParams *StyleParams `json:"valueParams,omitempty"`
}

//type Params struct {
//	Style *StyleParams `json:"style,omitempty"`
//}

type StyleParams struct {
	FontColor string `json:"fontColor,omitempty"`
	BgColor   string `json:"bgColor,omitempty"`
	//Border    []excelize.Border `json:"border,omitempty"`
	Width  float64 `json:"width,omitempty"`
	Height float64 `json:"height,omitempty"`
}

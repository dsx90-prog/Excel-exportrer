package model

// RequestData — главная структура запроса
type RequestData struct {
	Table map[string]interface{} `json:"table"`
}

type Data map[string]BaseFields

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
	FieldMap        map[string]FieldTable `json:"fieldMap"`
	MergeColumn     *int                  `json:"mergeColumn,omitempty"`
	APIUrl          string                `json:"apiUrl,omitempty"`
	AuthToken       *string               `json:"authToken,omitempty"`
	ResponseDataMap map[string]string     `json:"responseDataMap,omitempty"`
	Method          *string               `json:"method,omitempty"`
}

func (t ApiTable) Fields() interface{} {
	return t
}

type Cell struct {
	Value       string       `json:"value"`
	ValueStyle  *StyleParams `json:"valueStyle,omitempty"`
	MergeColumn *int         `json:"mergeColumn,omitempty"`
}

func (t Cell) Fields() interface{} {
	return t
}

type FieldTable struct {
	Title      *string      `json:"title"`
	TitleStyle *StyleParams `json:"titleStyle,omitempty"`
	Value      *string      `json:"value,omitempty"`
	ValueStyle *StyleParams `json:"valueStyle,omitempty"`
}

type StyleParams struct {
	FontColor string `json:"fontColor,omitempty"`
	BgColor   string `json:"bgColor,omitempty"`
	//Border    []excelize.Border `json:"border,omitempty"`
	Width  float64 `json:"width,omitempty"`
	Height float64 `json:"height,omitempty"`
}

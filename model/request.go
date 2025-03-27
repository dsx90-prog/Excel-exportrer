package model

// RequestData — главная структура запроса
type RequestData map[string]map[string]interface{}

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
	FieldMap    map[string]FieldTable `json:"fieldMap"`
	MergeColumn *int                  `json:"mergeColumn,omitempty"`
	ApiConfig   *ApiConfig            `json:"apiConfig,omitempty"`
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

type ApiConfig struct {
	Url               string            `json:"url,omitempty"`
	Method            string            `json:"method,omitempty"` // Default value GET
	Token             string            `json:"token,omitempty"`
	ResponseStructMap ResponseStructMap `json:"responseStructMap,omitempty"`
	RequestStructMap  RequestStructMap  `json:"requestStructMap,omitempty"`
}

func (c ApiConfig) Values() ApiConfig {
	if c.Method == "" {
		c.Method = "GET"
	}

	return c
}

type ResponseStructMap struct {
	DataField  string `json:"dataField,omitempty"`
	Page       string `json:"page,omitempty"`
	TotalPages string `json:"totalPages,omitempty"`
	TotalCount string `json:"totalCount,omitempty"`
}

// Values Устанавливаю значения по умолчанию
func (r ResponseStructMap) Values() ResponseStructMap {
	if r.DataField == "" {
		r.DataField = "results"
	}
	if r.TotalPages == "" {
		r.TotalPages = "totalPages"
	}
	if r.Page == "" {
		r.Page = "page"
	}
	if r.TotalCount == "" {
		r.TotalCount = "count"
	}

	return r
}

type RequestStructMap struct {
	//DataField string
	Page    string
	Limit   string
	Filters string
}

// Values Устанавливаю значения по умолчанию
func (r RequestStructMap) Values() RequestStructMap {
	if r.Limit == "" {
		r.Limit = "limit"
	}
	if r.Page == "" {
		r.Page = "page"
	}
	if r.Filters == "" {
		r.Filters = "filters"
	}

	return r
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

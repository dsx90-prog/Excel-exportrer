package model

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

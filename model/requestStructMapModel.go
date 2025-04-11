package model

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

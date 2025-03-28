package model

import (
	"fmt"
	"reflect"
)

// RequestData — главная структура запроса
type RequestData map[string]map[string]interface{}

type Data map[string]BaseFields

type Structures interface {
	isEmptyStruct() bool
}

type Validate interface {
	Validation() error
}

type BaseFields interface {
	Validate
	Fields() interface{}
}

type Table struct {
	FieldMap    map[string]FieldTable `json:"fieldMap"`
	MergeColumn int                   `json:"mergeColumn,omitempty"`
}

func (t Table) Fields() interface{} {
	return t
}

func (t Table) Validation() error {
	return nil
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
	Title      string      `json:"title"`
	TitleStyle StyleParams `json:"titleStyle,omitempty"`
	Value      string      `json:"value,omitempty"`
	ValueStyle StyleParams `json:"valueStyle,omitempty"`
}

func (t FieldTable) Validation() (err error) {
	err = t.TitleStyle.Validation()
	if err != nil {
		return fmt.Errorf("titleStyle / %s", err.Error())
	}
	err = t.ValueStyle.Validation()
	if err != nil {
		return fmt.Errorf("valueStyle / %s", err.Error())
	}
	return nil
}

// Функция для проверки структуры на пустоту
func isEmptyStruct(s interface{}) bool {
	return reflect.DeepEqual(s, reflect.Zero(reflect.TypeOf(s)).Interface())
}

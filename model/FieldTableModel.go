package model

import (
	"errors"
	"fmt"
)

type FieldTable struct {
	Attribute  string      `json:"attribute"`
	Title      string      `json:"title"`
	TitleStyle StyleParams `json:"titleStyle,omitempty"`
	Value      string      `json:"value,omitempty"`
	ValueStyle StyleParams `json:"valueStyle,omitempty"`
}

func (t FieldTable) Fields() interface{} {
	return t
}

func (t FieldTable) Find(data interface{}) (BaseFields, error) {
	find, err := Find(t, data)
	if err != nil {
		return nil, errors.New(fmt.Sprintf("field: %s", err.Error()))
	}
	return find.(FieldTable), nil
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

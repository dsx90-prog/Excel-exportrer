package model

import (
	"errors"
	"fmt"
)

type Cell struct {
	Value       string      `json:"value"`
	ValueStyle  StyleParams `json:"valueStyle,omitempty"`
	MergeColumn int         `json:"mergeColumn,omitempty"`
}

func (t Cell) Fields() interface{} {
	return t
}

func (t Cell) Validation() error {
	err := t.ValueStyle.Validation()
	if err != nil {
		return errors.New(fmt.Sprintf("valueStyle: %s", err.Error()))
	}
	return nil
}

func (t Cell) Find(data interface{}) (BaseFields, error) {
	find, err := Find(t, data)
	if err != nil {
		return nil, errors.New(fmt.Sprintf("cell: %s", err.Error()))
	}
	return find.(Cell), nil
}

package model

import "errors"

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
		return errors.New("valueStyle: " + err.Error())
	}
	return nil
}

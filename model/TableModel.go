package model

import (
	"errors"
	"fmt"
)

type ApiTable struct {
	FieldMap    FieldMap   `json:"fieldMap"`
	MergeColumn int        `json:"mergeColumn,omitempty"`
	ApiConfig   *ApiConfig `json:"apiConfig,omitempty"`
}

func (t ApiTable) Fields() interface{} {
	return t
}

type FieldMap []FieldTable

func (f FieldMap) Find(data interface{}) error {
	keys := make([]string, 0, len(data.([]interface{})))
	for _, value := range data.([]interface{}) {
		field, err := new(FieldTable).Load(value)
		if err != nil {
			return err
		}
		keys = append(keys, value.(map[string]interface{})["attribute"].(string))
		f = append(f, field.(FieldTable))
	}
	return nil
}

func (t ApiTable) Load(data interface{}) (BaseFields, error) {
	find, err := Load(t, data)
	if err != nil {
		return nil, errors.New(fmt.Sprintf("fieldMap: %s", err.Error()))
	}
	return find.(ApiTable), nil
}

func (t ApiTable) Validation() (err error) {
	for idx, field := range t.FieldMap {
		err = field.Validation()
		if err != nil {
			return errors.New(fmt.Sprintf("fieldMap / %s / %s", idx, err.Error()))
		}
	}

	if t.ApiConfig != nil {
		err = t.ApiConfig.Validation()
		if err != nil {
			return err
		}
	}

	return nil
}

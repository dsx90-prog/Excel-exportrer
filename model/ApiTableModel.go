package model

import (
	"errors"
	"fmt"
)

type ApiTable struct {
	FieldMap    map[string]FieldTable `json:"fieldMap"`
	MergeColumn *int                  `json:"mergeColumn,omitempty"`
	ApiConfig   *ApiConfig            `json:"apiConfig,omitempty"`
}

func (t ApiTable) Fields() interface{} {
	return t
}

func (t ApiTable) Validation() (err error) {
	for idx, field := range t.FieldMap {
		err = field.Validation()
		if err != nil {
			return errors.New(fmt.Sprintf("fieldMap / %s / %s", idx, err.Error()))
		}
	}

	err = t.ApiConfig.Validation()
	if err != nil {
		return err
	}
	return nil
}

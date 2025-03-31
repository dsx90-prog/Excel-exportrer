package model

import (
	"github.com/mitchellh/mapstructure"
	"reflect"
)

// RequestData — главная структура запроса
type RequestData []Sheet

type Sheet struct {
	Title string                 `json:"title"`
	Table map[string]interface{} `json:"table"`
}

type SheetModels struct {
	Title string `json:"title"`
	Table Data   `json:"table"`
}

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
	Find(data interface{}) (BaseFields, error)
}

// Функция для проверки структуры на пустоту
func isEmptyStruct(s interface{}) bool {
	return reflect.DeepEqual(s, reflect.Zero(reflect.TypeOf(s)).Interface())
}

func Find(model interface{}, data interface{}) (interface{}, error) {
	err := mapstructure.Decode(data, &model)
	if err != nil {
		return nil, err
	}
	return model, nil
}

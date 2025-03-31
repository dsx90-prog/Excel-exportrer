package model

import (
	"github.com/mitchellh/mapstructure"
	"reflect"
)

// RequestData — главная структура запроса
type RequestData struct {
	Structure []Sheet `json:"structure"`
	Save      Save    `json:"save"`
}

type Save struct {
	//PlaceOfConservation string `json:"placeOfConservation"` // local, google
	GoogleDrive *GoogleDrive `json:"googleDrive,omitempty"`
	Local       bool         `json:"local"`
}

type GoogleDrive struct {
	Permissions *Permissions `json:"permissions"`
}

type Permissions map[string]string

func (p Permissions) Values() Permissions {
	if len(p) == 0 {
		p = map[string]string{
			"anyone": "reader",
		}
	}
	return p
}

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
	Load(data interface{}) (BaseFields, error)
}

// Функция для проверки структуры на пустоту
func isEmptyStruct(s interface{}) bool {
	return reflect.DeepEqual(s, reflect.Zero(reflect.TypeOf(s)).Interface())
}

func Load(model interface{}, data interface{}) (interface{}, error) {
	err := mapstructure.Decode(data, &model)
	if err != nil {
		return nil, err
	}
	return model, nil
}

package service

import (
	"excelExporter/model"
	"fmt"
	"github.com/gin-gonic/gin"
)

// InvalidArgumentError indicates that the caller is in error and passed an
// incorrect value.
type InvalidArgumentError string

func (i InvalidArgumentError) Error() string {
	return string(i)
}

type InvalidCellDataError string

func (i InvalidCellDataError) Error() string {
	return string(i)
}

func ParseRequestData(ctx *gin.Context, request model.RequestData) ([]model.SheetModels, error) {
	sheets := make([]model.SheetModels, 0, len(request))
	for _, sheetData := range request {
		models, err := findSheetData(sheetData.Title, sheetData.Table)
		if err != nil {
			return nil, err
		}
		sheets = append(sheets, model.SheetModels{
			Title: sheetData.Title,
			Table: models,
		})
	}
	return sheets, nil
}

func findSheetData(sheetName string, sheetData map[string]interface{}) (model.Data, error) {
	models := make(model.Data)
	for cellKey, value := range sheetData {
		result, findErr := findModels(value.(map[string]interface{}))
		if findErr != nil {
			return nil, parseErr(sheetName, cellKey, findErr)
		}
		models[cellKey] = result
	}
	return models, nil
}

func findModels(data map[string]interface{}) (model.BaseFields, error) {
	if data["value"] != nil {
		return findAndValidate(data, &model.Cell{})
	}

	if data["apiConfig"] != nil {
		return findAndValidate(data, &model.ApiTable{})
	}

	//if data["fieldMap"] != nil {
	//	return findAndValidate(data, &model.Table{})
	//}

	return nil, nil
}

// Универсальная функция для проверки данных и заполнения структуры
func findAndValidate(data interface{}, pureModel model.BaseFields) (model.BaseFields, error) {
	if pureModel == nil {
		return nil, fmt.Errorf("model is null")
	}

	m, err := pureModel.Load(data)
	if err != nil {
		return nil, InvalidCellDataError(err.Error())
	}

	err = m.Validation()
	if err != nil {
		return nil, InvalidArgumentError(err.Error())
	}

	// Возвращаем разыменованный указатель
	return m, nil
}

func parseErr(sheetName string, cellKey string, err error) error {
	switch errType := err.(type) {
	case InvalidArgumentError:
		return InvalidArgumentError(
			fmt.Sprintf("invalid argument: %s / %s / %s", sheetName, cellKey, errType.Error()),
		)
	case InvalidCellDataError:
		return InvalidCellDataError(
			fmt.Sprintf("invalid cell data: %s / %s / %s", sheetName, cellKey, errType.Error()),
		)
	}
	return err
}

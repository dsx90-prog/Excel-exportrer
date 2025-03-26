package service

import (
	"encoding/json"
	"excelExporter/model"
	"excelExporter/service/api"
	"fmt"
	"github.com/xuri/excelize/v2"
	"reflect"
	"time"
)

type excelService struct {
	excel *excelize.File
	//apiService api.ApiService
}

func GenerateExcelFile(request model.Data) ([]byte, string, error) {
	e := excelService{
		excel: excelize.NewFile(),
	}
	sheetName := "Data"
	e.excel.SetSheetName("Sheet1", sheetName)

	sheet := excelSheet{
		file: e,
		name: sheetName,
	}

	e.rangeRequest(request, sheet)

	return e.createFile()
}

func (e excelService) rangeRequest(request model.Data, sheet excelSheet) {
	for cellIdx, cellData := range request {
		switch v := cellData.(type) {
		//case *model.Table:
		//	sheet.rangeTable(cellIdx, *v)
		case *model.ApiTable:
			sheet.rangeTable(cellIdx, *v)
		case *model.Cell:
			cell := GetCell(sheet, cellIdx)
			err := cell.SetData(v.Value, v.ValueStyle)
			if err != nil {
				continue
			}
			fmt.Println("Это структура B:", v)
		default:
			fmt.Println("Неизвестная структура")
		}
	}
}

type excelSheet struct {
	file excelService
	name string
}

func writeDataFromApi(apiUrl, authToken string, method *string, call func(data []map[string]interface{}), apiResponse api.APIResponse) error {
	r := api.NewRequest(apiUrl, authToken, method, &api.RequestStructMap{})
	return r.FetchDataWithPagination(call, apiResponse)
}

func (e excelService) createFile() ([]byte, string, error) {
	// Генерируем имя файла
	fileName := fmt.Sprintf("filtered_report_%d.xlsx", time.Now().Unix())

	// Сохранение в буфер
	buf, err := e.excel.WriteToBuffer()
	if err != nil {
		return nil, "", err
	}

	return buf.Bytes(), fileName, nil
}

// Функция для изменения тегов
func updateStructTags(obj interface{}, newTags map[string]string) interface{} {
	typ := reflect.TypeOf(obj)
	if typ.Kind() != reflect.Struct {
		panic("ожидается структура")
	}

	// Создаём новую структуру с обновлёнными тегами
	fields := make([]reflect.StructField, typ.NumField())

	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)

		// Проверяем, есть ли новый тег для поля
		if newTag, ok := newTags[field.Name]; ok {
			field.Tag = reflect.StructTag(newTag)
		}

		fields[i] = field
	}

	// Создаём новый тип структуры
	newType := reflect.StructOf(fields)

	// Создаём новый экземпляр структуры
	return reflect.New(newType).Interface()
}

// Копирование данных из одной структуры в другую
func copyData(from, to interface{}) error {
	data, err := json.Marshal(from)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, to)
}

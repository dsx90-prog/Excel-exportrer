package excel

import (
	"encoding/json"
	"excelExporter/model"
	"excelExporter/service/api"
	"fmt"
	"github.com/mitchellh/mapstructure"
	"github.com/xuri/excelize/v2"
	"reflect"
	"sync"
	"time"
)

type excelService struct {
	excel *excelize.File
	//apiService api.ApiService
	wg sync.WaitGroup
}

func GenerateExcelFile(request model.RequestData, modelTypes []reflect.Type) ([]byte, string, error) {
	e := excelService{
		excel: excelize.NewFile(),
	}

	for sheetName, sheetData := range request {
		e.createSheet(sheetName, sheetData, modelTypes)
	}

	// Ждём завершения всех горутин перед созданием файла
	e.wg.Wait()

	return e.createFile()
}

func (e *excelService) createSheet(sheetName string, sheetData map[string]interface{}, modelTypes []reflect.Type) {
	sheet := NewSheet(e, sheetName)

	convertedFieldForStructure := make(map[string]model.BaseFields)

	for key, value := range sheetData {
		if result, isValid := tryParse(value.(map[string]interface{}), modelTypes...); isValid {
			convertedFieldForStructure[key] = result
		}
	}

	// Увеличиваем счётчик горутин
	e.wg.Add(1)

	go func() {
		defer e.wg.Done() // Уменьшаем счётчик по завершении
		sheet.rangeSheetData(convertedFieldForStructure)
	}()
}

func (e *excelService) createFile() ([]byte, string, error) {
	// Генерируем имя файла
	fileName := fmt.Sprintf("filtered_report_%d.xlsx", time.Now().Unix())

	// Сохранение в буфер
	buf, err := e.excel.WriteToBuffer()
	if err != nil {
		return nil, "", err
	}

	return buf.Bytes(), fileName, nil
}

func writeDataFromApi(
	apiUrl string,
	authToken string,
	method *string,
	call func(data []map[string]interface{},
	), apiResponse api.APIResponse) error {
	r := api.NewRequest(apiUrl, authToken, method, &api.RequestStructMap{})
	return r.FetchDataWithPagination(call, apiResponse)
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

func tryParse(data map[string]interface{}, modelTypes ...reflect.Type) (model.BaseFields, bool) {
	//for _, modelType := range modelTypes {
	//	newModel := reflect.New(modelType).Interface() // Создаём новый экземпляр
	//	if err := mapstructure.Decode(data, newModel); err == nil {
	//		return newModel, true
	//	}
	//}
	if data["value"] != nil {
		return isValidTable(data, &model.Cell{})
	}

	if data["apiUrl"] != nil {
		return isValidTable(data, &model.ApiTable{})
	}

	if data["fieldMap"] != nil {
		return isValidTable(data, &model.Table{})
	}

	return nil, false
}

// Универсальная функция для проверки данных и заполнения структуры
func isValidTable(data interface{}, model model.BaseFields) (model.BaseFields, bool) {
	if model == nil {
		return nil, false
	}

	err := mapstructure.Decode(data, model)
	if err != nil {
		return nil, false
	}

	// Возвращаем разыменованный указатель
	return model, true
}

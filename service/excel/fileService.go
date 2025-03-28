package excel

import (
	"encoding/json"
	"excelExporter/model"
	"excelExporter/service/api"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/mitchellh/mapstructure"
	"github.com/xuri/excelize/v2"
	"reflect"
	"sync"
	"time"
)

// InvalidArgumentError indicates that the caller is in error and passed an
// incorrect value.
type InvalidArgumentError string

func (i InvalidArgumentError) Error() string {
	return "invalid argument: " + string(i)
}

func (i InvalidArgumentError) PureError() string {
	return string(i)
}

type InvalidCellDataError string

func (i InvalidCellDataError) Error() string {
	return "invalid cell data: " + string(i)
}

type fileService struct {
	excel *excelize.File
	wg    sync.WaitGroup
}

func GenerateFile(ctx *gin.Context, request model.RequestData) ([]byte, string, error) {
	f := fileService{
		excel: excelize.NewFile(),
	}

	for sheetName, sheetData := range request {
		err := f.createSheet(ctx, sheetName, sheetData)
		if err != nil {
			return nil, "", err
		}
	}

	// Ждём завершения всех горутин перед созданием файла
	f.wg.Wait()

	return f.createFile()
}

func (f *fileService) createSheet(ctx *gin.Context, sheetName string, sheetData map[string]interface{}) error {
	sheet, err := NewSheet(f, sheetName)
	if err != nil {
		return err
	}

	convertedFieldForStructure := make(map[string]model.BaseFields)

	for key, value := range sheetData {
		result, parseErr := tryParse(value.(map[string]interface{}))
		if parseErr != nil {
			switch parseErr.(type) {
			case InvalidArgumentError:
				return InvalidArgumentError(fmt.Sprintf("%s / %s / %s",
					sheetName,
					key,
					parseErr.(InvalidArgumentError).PureError(),
				))
			}
			return parseErr
		}
		convertedFieldForStructure[key] = result
	}

	// Увеличиваем счётчик горутин
	f.wg.Add(1)

	go func() {
		defer f.wg.Done() // Уменьшаем счётчик по завершении
		select {
		case <-ctx.Done(): // Если контекст отменен — выходим
			return
		default:
			sheet.rangeSheetData(ctx, convertedFieldForStructure)
		}
	}()

	return nil
}

func (f *fileService) createFile() ([]byte, string, error) {
	// Генерируем имя файла
	fileName := fmt.Sprintf("filtered_report_%d.xlsx", time.Now().Unix())

	// Сохранение в буфер
	buf, err := f.excel.WriteToBuffer()
	if err != nil {
		return nil, "", err
	}

	return buf.Bytes(), fileName, nil
}

func writeDataFromApi(ctx *gin.Context, params model.ApiConfig, call func(data []map[string]interface{}), apiResponse api.APIResponse) error {
	r := api.NewRequest(ctx, params)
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

func tryParse(data map[string]interface{}) (model.BaseFields, error) {
	if data["value"] != nil {
		return isValidTable(data, &model.Cell{})
	}

	if data["apiConfig"] != nil {
		return isValidTable(data, &model.ApiTable{})
	}

	if data["fieldMap"] != nil {
		return isValidTable(data, &model.Table{})
	}

	return nil, nil
}

// Универсальная функция для проверки данных и заполнения структуры
func isValidTable(data interface{}, model model.BaseFields) (result model.BaseFields, err error) {
	if model == nil {
		return nil, fmt.Errorf("model is null")
	}

	err = mapstructure.Decode(data, model)
	if err != nil {
		return nil, InvalidCellDataError(err.Error())
	}

	err = model.Validation()
	if err != nil {
		return nil, InvalidArgumentError(err.Error())
	}

	// Возвращаем разыменованный указатель
	return model, nil
}

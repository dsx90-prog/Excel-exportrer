package excel

import (
	"excelExporter/model"
	"excelExporter/service/api"
	"fmt"
	"github.com/gin-gonic/gin"
	"log"
	"reflect"
	"strconv"
	"unicode"
)

type Sheet struct {
	file *fileService
	name string
}

var idx int

func NewSheet(file *fileService, name string) (*Sheet, error) {
	idx++

	if idx == 1 {
		err := file.excel.SetSheetName(fmt.Sprintf("Sheet%d", idx), name)
		if err != nil {
			return nil, fmt.Errorf("the error of installation of the sheet: %s", err)
		}
	} else {
		if _, err := file.excel.NewSheet(name); err != nil {
			return nil, fmt.Errorf("the error of creating a sheet: %s", err)
		}
	}

	return &Sheet{
		file: file,
		name: name,
	}, nil
}

func (sheet Sheet) rangeSheetData(ctx *gin.Context, request model.Data) {
	for cellIdx, cellData := range request {
		switch v := cellData.(type) {
		//case *model.Table:
		//	sheet.rangeTable(cellIdx, *v)
		case *model.ApiTable:
			sheet.rangeTable(ctx, cellIdx, *v)
		case *model.Cell:
			cell := GetCell(sheet, cellIdx)
			err := cell.SetData(v.Value, v.ValueStyle)
			if err != nil {
				continue
			}
		default:
			fmt.Println("unknown structure")
		}
	}
}

func (sheet Sheet) rangeTable(ctx *gin.Context, startCell string, table model.ApiTable) {
	colSymbol, rowIndex, _ := splitLettersAndNumbers(startCell)
	colIndex := charToNumber([]rune(colSymbol)[0])

	columnKeys := make([]string, 0, len(table.FieldMap))

	// Заполняет шапку каждой колнки таблицы
	for key, field := range table.FieldMap {
		cell := fmt.Sprintf("%c%d", 'A'+colIndex-1, rowIndex)
		columnKeys = append(columnKeys, key)
		colIndex++

		err := GetCell(sheet, cell).SetData(field.Title, field.TitleStyle)
		if err != nil {
			continue
		}
	}
	rowIndex++

	// Заполнение данными
	recordDataFunc := func(data []map[string]interface{}) {
		for idx, row := range data {
			sheet.rangeColumn(table, columnKeys, row, idx+rowIndex)
		}
		rowIndex += len(data) - 1
	}

	// Записать занные из API
	if url := table.ApiConfig.Url; url != "" {
		var apiResponse api.APIResponse

		err := writeDataFromApi(ctx, table.ApiConfig.Values(), recordDataFunc, apiResponse)
		if err != nil {
			log.Printf("write data from Api error: %v", err)
		}
	}
}

func printStructTags(s interface{}) {
	t := reflect.TypeOf(s)

	// Если это указатель, разыменовываем его
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	// Проходим по полям структуры
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		jsonTag := field.Tag.Get("json") // Получаем тег "json"

		fmt.Printf("Поле: %s, Тип: %s, JSON тег: %s\n", field.Name, field.Type, jsonTag)
	}
}

func (sheet Sheet) rangeColumn(table model.ApiTable, columnKeys []string, row map[string]interface{}, rowIndex int) {
	for colIndexData, key := range columnKeys {
		cell := fmt.Sprintf("%c%d", 'A'+colIndexData, rowIndex)
		value, exists := ExtractNestedField(row, key)
		if !exists {
			value = table.FieldMap[key].Value
		}
		err := GetCell(sheet, cell).SetData(
			value,
			table.FieldMap[key].ValueStyle,
		)
		if err != nil {
			continue
		}
	}
}

func charToNumber(c rune) int {
	return int(c - 'A' + 1) // 'A' = 65, 'A' - 'A' = 0 → +1 = 1
}

// splitLettersAndNumbers разделяет строку на буквы и число
func splitLettersAndNumbers(s string) (string, int, error) {
	var (
		letters, numStr string
	)

	// Разбираем строку
	for _, r := range s {
		if unicode.IsLetter(r) {
			letters += string(r)
		} else if unicode.IsDigit(r) {
			numStr += string(r)
		}
	}

	// Преобразуем число
	num, err := strconv.Atoi(numStr)
	if err != nil {
		return "", 0, fmt.Errorf("the row is not indicated in: %s", s)
	}

	return letters, num, nil
}

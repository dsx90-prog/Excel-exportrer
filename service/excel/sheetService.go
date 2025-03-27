package excel

import (
	"excelExporter/model"
	"excelExporter/service/api"
	"fmt"
	"log"
	"strconv"
	"unicode"
)

type Sheet struct {
	file *excelService
	name string
}

var idx int

func NewSheet(file *excelService, name string) *Sheet {
	idx++

	if idx == 1 {
		err := file.excel.SetSheetName(fmt.Sprintf("Sheet%d", idx), name)
		if err != nil {
			fmt.Println("Ошибка установки листа:", err)
		}
	} else {
		if _, err := file.excel.NewSheet(name); err != nil {
			fmt.Println("Ошибка создания листа:", err)
		}
	}

	return &Sheet{
		file: file,
		name: name,
	}
}

func (sheet Sheet) rangeSheetData(request model.Data) {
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
		default:
			fmt.Println("Неизвестная структура")
		}
	}
}

func (sheet Sheet) rangeTable(startCell string, table model.ApiTable) {
	colSymbol, rowIndex, _ := splitLettersAndNumbers(startCell)
	colIndex := charToNumber([]rune(colSymbol)[0])

	columnKeys := make([]string, 0, len(table.FieldMap))

	// Заполняет шапку каждой колнки таблицы
	for key, field := range table.FieldMap {
		cell := fmt.Sprintf("%c%d", 'A'+colIndex-1, rowIndex)
		columnKeys = append(columnKeys, key)
		colIndex++

		err := GetCell(sheet, cell).SetData(*field.Title, field.TitleStyle)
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
	if table.APIUrl != "" {
		var apiResponse = api.APIResponse{}

		responseDataMap := table.ResponseDataMap
		// Новые теги для структуры
		newTags := map[string]string{
			"Page":       fmt.Sprintf(`json:"%s"`, responseDataMap["page"]),
			"TotalPages": fmt.Sprintf(`json:"%s"`, responseDataMap["totalPages"]),
			//"TotalCount": fmt.Sprintf(`json:"%s"`, responseDataMap.TotalCount),
		}

		// Создаём новую структуру с изменёнными тегами
		newStruct := updateStructTags(api.APIResponse{}, newTags)

		err := copyData(newStruct, &apiResponse)
		if err != nil {
			fmt.Println("Ошибка преобразования:", err)
			return
		}

		err = writeDataFromApi(table.APIUrl, *table.AuthToken, table.Method, recordDataFunc, apiResponse)
		if err != nil {
			log.Printf("getApiData error: %v", err)
		}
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
	var letters string
	var numStr string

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
		return "", 0, fmt.Errorf("число не найдено")
	}

	return letters, num, nil
}

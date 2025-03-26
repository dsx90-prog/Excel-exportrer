package service

import (
	"excelExporter/model"
	"excelExporter/service/api"
	"fmt"
	"log"
	"strconv"
	"unicode"
)

func (sheet excelSheet) rangeTable(startCell string, table model.ApiTable) {
	colSymbol, rowIndex, _ := splitLettersAndNumbers(startCell)
	colIndex := charToNumber([]rune(colSymbol)[0])

	columnKeys := make([]string, 0, len(table.FieldMap))

	// Заполняет шапку каждой колнки таблицы
	for key, field := range table.FieldMap {
		cell := fmt.Sprintf("%c%d", 'A'+colIndex-1, rowIndex)
		columnKeys = append(columnKeys, key)
		colIndex++

		err := GetCell(sheet, cell).SetData(*field.Title, field.TitleParams)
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

func (sheet excelSheet) rangeColumn(table model.ApiTable, columnKeys []string, row map[string]interface{}, rowIndex int) {
	for colIndexData, key := range columnKeys {
		cell := fmt.Sprintf("%c%d", 'A'+colIndexData, rowIndex)
		value, exists := ExtractNestedField(row, key)
		if !exists {
			value = table.FieldMap[key].Value
		}
		err := GetCell(sheet, cell).SetData(
			value,
			table.FieldMap[key].ValueParams,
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

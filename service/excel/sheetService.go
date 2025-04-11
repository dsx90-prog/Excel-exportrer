package excel

import (
	"excelExporter/model"
	"excelExporter/service/api"
	"fmt"
	"github.com/gin-gonic/gin"
	"log"
	"strconv"
	"sync"
	"unicode"
)

type Sheet struct {
	file        *fileService
	styleHashes sync.Map
	name        string
}

func NewSheet(file *fileService, name string, idx int) (*Sheet, error) {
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

func (sheet *Sheet) writeSheetData(ctx *gin.Context, request map[string]model.Cell) {
	for cellIdx, cellData := range request {
		if cellData.FieldMap != nil {
			sheet.rangeTable(ctx, cellIdx, cellData)
		} else {
			cell := GetCell(sheet, cellIdx)
			err := cell.SetData(*cellData.Value, cellData.ValueStyle)
			if err != nil {
				continue
			}
		}
	}
}

func (sheet *Sheet) rangeTable(ctx *gin.Context, startCell string, table model.Cell) {
	colSymbol, rowIndex, _ := splitLettersAndNumbers(startCell)
	colIndex := charToNumber([]rune(colSymbol)[0])

	columnKeys := make([]string, 0, len(table.FieldMap))

	// Заполняет шапку каждой колнки таблицы
	for _, field := range table.FieldMap {
		if field.Attribute == nil {
			continue
		}
		cell := fmt.Sprintf("%c%d", 'A'+colIndex-1, rowIndex)

		columnKeys = append(columnKeys, *field.Attribute)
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
	if table.APIConfig != nil {
		apiConfig := *table.APIConfig
		if url := apiConfig.Url; url != "" {
			var apiResponse api.APIResponse

			err := writeDataFromApi(ctx, apiConfig, recordDataFunc, apiResponse)
			if err != nil {
				log.Printf("write data from Api error: %v", err)
			}
		}
	}

}

func (sheet *Sheet) rangeColumn(table model.Cell, columnKeys []string, row map[string]interface{}, rowIndex int) {
	for i, key := range columnKeys {
		cell := fmt.Sprintf("%c%d", 'A'+i, rowIndex)
		value, exists := ExtractNestedField(row, key)
		if !exists {
			value = table.FieldMap[i].Value
		}
		err := GetCell(sheet, cell).SetData(
			value,
			table.FieldMap[i].ValueStyle,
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

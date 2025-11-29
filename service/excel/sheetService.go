package excel

import (
	"excelExporter/model"
	"excelExporter/service/api"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
	"log"
	"strconv"
	"sync"
	"unicode"
)

// Sheet represents an Excel worksheet with its associated data and styles
type Sheet struct {
	excelFile   *excelize.File
	sheetName   string
	styleHashes sync.Map
}

// NewSheet creates a new Sheet instance with the given Excel file and sheet name
func NewSheet(excelFile *excelize.File, sheetName string, idx int) (*Sheet, error) {
	sheet := &Sheet{
		excelFile: excelFile,
		sheetName: sheetName,
	}

	if idx == 1 {
		// For the first sheet, rename the default sheet
		if err := excelFile.SetSheetName("Sheet1", sheetName); err != nil {
			return nil, fmt.Errorf("failed to rename default sheet: %w", err)
		}
	} else {
		// For additional sheets, create new ones
		if _, err := excelFile.NewSheet(sheetName); err != nil {
			return nil, fmt.Errorf("failed to create new sheet: %w", err)
		}
	}

	return sheet, nil
}

// writeSheetData writes data to the worksheet
func (s *Sheet) writeSheetData(ctx *gin.Context, request map[string]model.Cell) {
	for cellIdx, cellData := range request {
		if cellData.FieldMap != nil {
			s.rangeTable(ctx, cellIdx, cellData)
		} else if cellData.Value != nil {
			cell := GetCell(s, cellIdx)
			if cell == nil {
				log.Printf("Error: failed to get cell for %s", cellIdx)
				continue
			}
			err := cell.SetData(*cellData.Value, cellData.ValueStyle)
			if err != nil {
				log.Printf("Error setting cell data for %s: %v", cellIdx, err)
			}
		} else {
			log.Printf("Warning: cell %s has no value or field map", cellIdx)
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
		value, exists := extractNestedField(row, key)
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

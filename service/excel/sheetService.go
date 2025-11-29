package excel

import (
	"excelExporter/model"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
	"log"
	"strconv"
	"unicode"
)

// Sheet represents an Excel worksheet with its associated data and styles
type Sheet struct {
	excelFile  *excelize.File
	sheetName  string
	objectPool *ObjectPool
}

// NewSheet creates a new Sheet instance with the given Excel file and sheet name
func NewSheet(excelFile *excelize.File, sheetName string, idx int) (*Sheet, error) {
	sheet := &Sheet{
		excelFile:  excelFile,
		sheetName:  sheetName,
		objectPool: globalPool,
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
	// Get a cell map from the pool
	cellMap := s.objectPool.GetCellMap()
	defer s.objectPool.PutCellMap(cellMap)

	// Process all cells
	for cellIdx, cellData := range request {
		if cellData.FieldMap != nil {
			s.rangeTable(ctx, cellIdx, cellData)
		} else if cellData.Value != nil {
			cell := GetCell(s, cellIdx)
			if cell == nil {
				log.Printf("Error: failed to get cell for %s", cellIdx)
				continue
			}
			// Create a new map for this cell
			cellValue := make(map[string]interface{})
			cellValue[cell.cell] = cellData.Value

			err := cell.SetData(cellValue, cellData.ValueStyle)
			if err != nil {
				log.Printf("Error setting cell data for %s: %v", cellIdx, err)
			}
			// Clear the cell map for the next iteration
			delete(cellMap, cellIdx)
		} else {
			log.Printf("Warning: cell %s has no value or field map", cellIdx)
		}
	}
}

func (sheet *Sheet) rangeTable(ctx *gin.Context, startCell string, table model.Cell) {
	colSymbol, rowIndex, _ := splitLettersAndNumbers(startCell)
	colIndex := charToNumber([]rune(colSymbol)[0])

	columnKeys := make([]string, 0, len(table.FieldMap))

	// Заполняет шапку каждой колонки таблицы
	for _, field := range table.FieldMap {
		if field.Attribute == nil {
			continue
		}
		cell := fmt.Sprintf("%c%d", 'A'+colIndex-1, rowIndex)

		columnKeys = append(columnKeys, *field.Attribute)
		colIndex++

		// Используем CellPool для получения ячейки
		cellObj := GetCell(sheet, cell)
		if cellObj != nil {
			// Create a map for the cell value
			cellValue := make(map[string]interface{})
			cellValue[cell] = field.Title

			if err := cellObj.SetData(cellValue, field.TitleStyle); err != nil {
				log.Printf("Error setting cell data for %s: %v", cell, err)
			}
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

	// Записать данные из API
	if table.APIConfig != nil {
		apiConfig := *table.APIConfig
		if url := apiConfig.Url; url != "" {
			// In a real application, you would make an API call here
			// For now, we'll just log that we would call the API
			log.Printf("Would call API: %s", apiConfig.Url)
			recordDataFunc([]map[string]interface{}{})
		}
	}
}

func (sheet *Sheet) rangeColumn(table model.Cell, columnKeys []string, row map[string]interface{}, rowIndex int) {
	colIndex := 0

	for _, key := range columnKeys {
		cell := fmt.Sprintf("%c%d", 'A'+colIndex, rowIndex)
		colIndex++

		if value, ok := row[key]; ok {
			cellObj := GetCell(sheet, cell)
			if cellObj != nil {
				cellValue := make(map[string]interface{})
				cellValue[cell] = value
				if err := cellObj.SetData(cellValue, table.ValueStyle); err != nil {
					log.Printf("Error setting cell data for %s: %v", cell, err)
				}
			}
		} else {
			// Handle missing key (optional: log or set default value)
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

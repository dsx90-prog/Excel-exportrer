package service

import (
	"encoding/json"
	"excelExporter/model"
	"fmt"
	"github.com/xuri/excelize/v2"
	"log"
	"strings"
)

type CellData struct {
	sheet excelSheet
	cell  string
}

func getCellIndex(colIndex uint8) string {
	return fmt.Sprintf("%c1", 'A'+colIndex-1)
}

func GetCell(sheet excelSheet, cell string) *CellData {
	return &CellData{
		sheet: sheet,
		cell:  cell,
	}
}

func (cell CellData) SetValue(value interface{}) error {
	err := cell.sheet.file.excel.SetCellValue(cell.sheet.name, cell.cell, value)
	if err != nil {
		return err
	}
	return nil
}

func (cell CellData) SetStyle(styleID int) error {
	err := cell.sheet.file.excel.SetCellStyle(cell.sheet.name, cell.cell, cell.cell, styleID)
	if err != nil {
		return err
	}
	return nil
}

func (cell CellData) SetData(value interface{}, params *model.StyleParams) error {
	err := cell.SetValue(value)
	if err != nil {
		return err
	}

	// Применение стилей, если есть
	err = cell.SetStyle(cell.generateStyle(params))
	if err != nil {
		return err
	}
	return nil
}

// ExtractNestedField рекурсивно извлекает вложенные поля по указанному пути
func ExtractNestedField(data map[string]interface{}, path string) (interface{}, bool) {
	keys := strings.Split(path, ".")
	var current interface{} = data

	for _, key := range keys {
		if m, ok := current.(map[string]interface{}); ok {
			if value, exists := m[key]; exists {
				current = value
			} else {
				return nil, false
			}
		} else {
			return nil, false
		}
	}
	return current, true
}

func (cell CellData) generateStyle(field *model.StyleParams) int {
	styleMap := buildStyleMap(field)

	style, err := mapToStyle(styleMap)
	if err != nil {
		log.Println("Ошибка преобразования стиля:", err)
	}

	styleID, err := cell.sheet.file.excel.NewStyle(style)
	if err != nil {
		log.Println("Ошибка применения стиля:", err)
	}

	return styleID
}

// Преобразование map[string]interface{} в структуру excelize.Style
func mapToStyle(styleMap map[string]interface{}) (*excelize.Style, error) {
	styleJSON, err := json.Marshal(styleMap)
	if err != nil {
		return nil, err
	}

	var style excelize.Style
	if err := json.Unmarshal(styleJSON, &style); err != nil {
		return nil, err
	}

	return &style, nil
}

func buildStyleMap(params *model.StyleParams) map[string]interface{} {
	styleMap := make(map[string]interface{})

	// Helper function to add style properties (font color, fill color, border)
	addStyle := func(params *model.StyleParams) {
		if params != nil {
			if params.FontColor != "" {
				styleMap["font"] = map[string]interface{}{
					"color": params.FontColor,
				}
			}
			if params.BgColor != "" {
				styleMap["fill"] = map[string]interface{}{
					"type":    "pattern",
					"color":   []string{params.BgColor},
					"pattern": 1,
				}
			}
		}
	}

	if params != nil {
		addStyle(params)
	}

	return styleMap
}

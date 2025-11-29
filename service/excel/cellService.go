package excel

import (
	"excelExporter/model"
	"fmt"
	"log"
)

// CellData represents a cell in an Excel worksheet
type CellData struct {
	sheet *Sheet
	cell  string
}

// GetCell returns a new CellData instance for the specified sheet and cell
func GetCell(sheet *Sheet, cell string) *CellData {
	return &CellData{
		sheet: sheet,
		cell:  cell,
	}
}

func (cell *CellData) SetData(value interface{}, styles *model.Style) error {
	err := cell.SetValue(value)
	if err != nil {
		return err
	}

	if styles != nil {
		// Применение стилей, если есть
		err = cell.SetStyle(cell.buildStyle(*styles))
		if err != nil {
			return err
		}
	}
	return nil
}

// SetValue sets the value of the cell
func (cell *CellData) SetValue(value interface{}) error {
	err := cell.sheet.excelFile.SetCellValue(cell.sheet.sheetName, cell.cell, value)
	if err != nil {
		return fmt.Errorf("failed to set cell value: %w", err)
	}
	return nil
}

// SetStyle applies the specified style to the cell
func (cell *CellData) SetStyle(styleID int) error {
	err := cell.sheet.excelFile.SetCellStyle(cell.sheet.sheetName, cell.cell, cell.cell, styleID)
	if err != nil {
		return fmt.Errorf("failed to set cell style: %w", err)
	}
	return nil
}

// buildStyle создает стиль для ячейки с кешированием
func (cell *CellData) buildStyle(params model.Style) int {
	hashParams, err := hashStruct(params)
	if err != nil {
		log.Println("Ошибка сериализации стиля:", err)
		return 0
	}

	// Проверка кеша
	if styleID, ok := cell.sheet.styleHashes.Load(hashParams); ok {
		return styleID.(int)
	}

	// Создаем новый стиль
	style := createStyle(params)

	// Создаем стиль в Excel
	styleID, err := cell.sheet.excelFile.NewStyle(&style)
	if err != nil {
		log.Println("Ошибка при создании стиля:", err)
		return 0
	}

	// Сохраняем в кеш
	cell.sheet.styleHashes.Store(hashParams, styleID)

	return styleID
}

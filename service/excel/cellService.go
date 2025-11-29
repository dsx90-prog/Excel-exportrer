package excel

import (
	"encoding/binary"
	"excelExporter/model"
	"fmt"
	"hash/fnv"
	"log"
	"sync"
)

// CellData represents a cell in an Excel worksheet
type CellData struct {
	sheet    *Sheet
	cell     string
	valueMap map[string]interface{} // Reused map for setting cell values
}

// Reset clears the CellData for reuse
func (c *CellData) Reset() {
	c.sheet = nil
	c.cell = ""
	// Clear the value map
	for k := range c.valueMap {
		delete(c.valueMap, k)
	}
}

// GetCell returns a CellData instance from the pool for the specified sheet and cell
func GetCell(sheet *Sheet, cell string) *CellData {
	cellData := CellPool.Get()
	cellData.sheet = sheet
	cellData.cell = cell
	if cellData.valueMap == nil {
		cellData.valueMap = make(map[string]interface{}, 1)
	}
	return cellData
}

// SetData sets the value and style for the cell
func (cell *CellData) SetData(values map[string]interface{}, styles *model.Style) error {
	// Get the value for this specific cell
	value, ok := values[cell.cell]
	if !ok {
		return fmt.Errorf("no value found for cell %s", cell.cell)
	}

	// Set the cell value
	if err := cell.SetValue(value); err != nil {
		return err
	}

	// Apply styles if provided
	if styles != nil {
		styleID := cell.buildStyle(*styles)
		if styleID > 0 {
			if err := cell.SetStyle(styleID); err != nil {
				return err
			}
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

// styleCache глобальный кеш для стилей
var styleCache = struct {
	sync.RWMutex
	m map[uint64]int
}{
	m: make(map[uint64]int),
}

// buildStyle создает стиль для ячейки с кешированием
func (cell *CellData) buildStyle(params model.Style) int {
	// Вычисляем хеш параметров стиля
	hash := fnv.New64a()
	err := binary.Write(hash, binary.LittleEndian, params)
	if err != nil {
		log.Println("Ошибка при хешировании стиля:", err)
		return 0
	}
	key := hash.Sum64()

	// Проверяем кеш
	styleCache.RLock()
	if styleID, ok := styleCache.m[key]; ok {
		styleCache.RUnlock()
		return styleID
	}
	styleCache.RUnlock()

	// Создаем новый стиль
	style := createStyle(params)

	// Создаем стиль в Excel
	styleID, err := cell.sheet.excelFile.NewStyle(&style)
	if err != nil {
		log.Println("Ошибка при создании стиля:", err)
		return 0
	}

	// Сохраняем в кеш
	styleCache.Lock()
	styleCache.m[key] = styleID
	styleCache.Unlock()

	return styleID
}

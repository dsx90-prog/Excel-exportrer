package excel

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"excelExporter/model"
	"github.com/xuri/excelize/v2"
	"log"
	"strings"
)

type CellData struct {
	sheet Sheet
	cell  string
}

func GetCell(sheet *Sheet, cell string) *CellData {
	return &CellData{
		sheet: *sheet,
		cell:  cell,
	}
}

func (cell *CellData) SetValue(value interface{}) error {
	err := cell.sheet.file.excel.SetCellValue(cell.sheet.name, cell.cell, value)
	if err != nil {
		return err
	}
	return nil
}

func (cell *CellData) SetStyle(styleID int) error {
	err := cell.sheet.file.excel.SetCellStyle(cell.sheet.name, cell.cell, cell.cell, styleID)
	if err != nil {
		return err
	}
	return nil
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

// hashStruct хеширует структуру
func hashStruct(data interface{}) (string, error) {
	log.Println("hashStruct: ", data)
	jsonData, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256(jsonData)
	return hex.EncodeToString(hash[:]), nil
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

	style := excelize.Style{}

	isNewStyle := false

	if params.Font != nil {
		font := params.Font
		style.Font = &excelize.Font{
			Color:     *font.Color,
			Underline: font.Underline,
			Size:      font.Size,
			Bold:      font.Bold,
			Italic:    font.Italic,
			Strike:    font.Strike,
		}
		isNewStyle = true
	}

	if params.Alignment != nil {
		alignment := params.Alignment
		style.Alignment = &excelize.Alignment{
			Horizontal:      alignment.Horizontal,
			Indent:          alignment.Indent,
			JustifyLastLine: alignment.JustifyLastLine,
			ReadingOrder:    alignment.ReadingOrder,
			RelativeIndent:  alignment.RelativeIndent,
			ShrinkToFit:     alignment.ShrinkToFit,
			TextRotation:    alignment.TextRotation,
			Vertical:        alignment.Vertical,
			WrapText:        alignment.WrapText,
		}
		isNewStyle = true
	}

	if params.BorderColor != "" {
		style.Border = []excelize.Border{
			{Type: "thin", Color: params.BorderColor},
		}
		isNewStyle = true
	}

	if params.BgColor != "" {
		style.Fill = excelize.Fill{
			Pattern: 1,
			Type:    "pattern",
			Color:   []string{params.BgColor},
		}
		isNewStyle = true
	}

	// Проверяем, есть ли изменения в стиле
	if isNewStyle == false {
		return 0
	}

	// Создаем стиль в Excel
	styleID, err := cell.sheet.file.excel.NewStyle(&style)
	if err != nil {
		log.Println("Ошибка при создании стиля:", err)
		return 0
	}

	// Сохраняем в кеш
	cell.sheet.styleHashes.Store(hashParams, styleID)

	return styleID
}

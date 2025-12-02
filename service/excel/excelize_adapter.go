package excel

import (
	"bytes"
	"github.com/xuri/excelize/v2"
)

// excelizeAdapter адаптирует excelize.File под наш интерфейс ExcelFile
type excelizeAdapter struct {
	*excelize.File
}

// NewExcelizeAdapter создает новый адаптер для excelize.File
func NewExcelizeAdapter(file *excelize.File) ExcelFile {
	return &excelizeAdapter{File: file}
}

// GetSheetList возвращает список листов в книге
func (a *excelizeAdapter) GetSheetList() []string {
	return a.File.GetSheetList()
}

// DeleteSheet удаляет лист по имени
func (a *excelizeAdapter) DeleteSheet(sheet string) error {
	a.File.DeleteSheet(sheet)
	return nil // excelize.DeleteSheet не возвращает ошибку
}

// GetSheetIndex возвращает индекс листа по имени
func (a *excelizeAdapter) GetSheetIndex(sheet string) (int, error) {
	return a.File.GetSheetIndex(sheet)
}

// SetActiveSheet устанавливает активный лист по индексу
func (a *excelizeAdapter) SetActiveSheet(index int) {
	a.File.SetActiveSheet(index)
}

// SetBatchStyles применяет стили к ячейкам пачками
func (a *excelizeAdapter) SetBatchStyles(sheet string, styles map[string]excelize.Style) error {
	for cell, style := range styles {
		styleID, err := a.NewStyle(&style)
		if err != nil {
			return err
		}
		if err := a.SetCellStyle(sheet, cell, cell, styleID); err != nil {
			return err
		}
	}
	return nil
}

func (a *excelizeAdapter) SetColumnsWidth(sheet string, widths map[string]float64) error {
	for col, width := range widths {
		if err := a.SetColWidth(sheet, col, col, width); err != nil {
			return err
		}
	}
	return nil
}

func (a *excelizeAdapter) WriteToBuffer() (*bytes.Buffer, error) {
	return a.File.WriteToBuffer()
}

// SaveAs сохраняет файл с указанным именем
func (a *excelizeAdapter) SaveAs(name string, opts ...excelize.Options) error {
	return a.File.SaveAs(name, opts...)
}

// SetConditionalFormat применяет условное форматирование
func (a *excelizeAdapter) SetConditionalFormat(sheet, rangeRef string, formatSet []excelize.ConditionalFormatOptions) error {
	return a.File.SetConditionalFormat(sheet, rangeRef, formatSet)
}

// SetCellFormula устанавливает формулу для ячейки
func (a *excelizeAdapter) SetCellFormula(sheet, cell, formula string, opts ...excelize.FormulaOpts) error {
	return a.File.SetCellFormula(sheet, cell, formula, opts...)
}

// SetCellHyperLink устанавливает гиперссылку для ячейки
func (a *excelizeAdapter) SetCellHyperLink(sheet, cell, link, linkType string, opts ...excelize.HyperlinkOpts) error {
	return a.File.SetCellHyperLink(sheet, cell, link, linkType, opts...)
}

// MergeCell объединяет ячейки
func (a *excelizeAdapter) MergeCell(sheet, hCell, vCell string) error {
	return a.File.MergeCell(sheet, hCell, vCell)
}

// SetBatchData устанавливает значения для нескольких ячеек
func (a *excelizeAdapter) SetBatchData(cells map[string]interface{}) error {
	sheets := make(map[string]map[string]interface{})

	// Группируем ячейки по листам
	for cell, value := range cells {
		sheet := "Sheet1" // По умолчанию используем первый лист
		if len(cell) > 0 && cell[0] == '!' {
			// Если указан лист в формате "Sheet1!A1"
			if idx := bytes.IndexByte([]byte(cell), '!'); idx > 0 {
				sheet = cell[1:idx]
				cell = cell[idx+1:]
			}
		}

		if _, exists := sheets[sheet]; !exists {
			sheets[sheet] = make(map[string]interface{})
		}
		sheets[sheet][cell] = value
	}

	// Устанавливаем значения для каждого листа
	for sheetName, sheetCells := range sheets {
		for cell, value := range sheetCells {
			if err := a.SetCellValue(sheetName, cell, value); err != nil {
				return err
			}
		}
	}

	return nil
}

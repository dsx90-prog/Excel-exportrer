package excel

import (
	"excelExporter/model"
	"fmt"
	"github.com/xuri/excelize/v2"
)

type sheetProcessor struct {
	file ExcelFile
}

// NewSheetProcessor создает новый процессор для листов
func NewSheetProcessor(file ExcelFile) TaskProcessor {
	return &sheetProcessor{
		file: file,
	}
}

// ProcessTask обрабатывает задачу генерации листа
func (p *sheetProcessor) ProcessTask(task *SheetTask) error {
	sheetData := task.SheetData

	// Создаем новый лист
	sheetName := sheetData.Title
	if sheetName == "" {
		sheetName = fmt.Sprintf("Sheet%d", task.Index+1)
	}

	if task.Index > 0 {
		_, err := p.file.NewSheet(sheetName)
		if err != nil {
			return fmt.Errorf("failed to create sheet %s: %w", sheetName, err)
		}
	} else {
		// Для первого листа используем существующий
		sheetName = "Sheet1"
	}

	// Применяем стили
	if err := p.applyStyles(sheetName, sheetData); err != nil {
		return fmt.Errorf("failed to apply styles: %w", err)
	}

	// Заполняем данные
	if err := p.fillData(sheetName, sheetData); err != nil {
		return fmt.Errorf("failed to fill data: %w", err)
	}

	// Устанавливаем ширину столбцов
	if err := p.setColumnWidths(sheetName, sheetData); err != nil {
		return fmt.Errorf("failed to set column widths: %w", err)
	}

	return nil
}

func (p *sheetProcessor) applyStyles(sheetName string, sheetData model.Sheet) error {
	// Применяем стили к ячейкам
	for coord, cell := range sheetData.Table {
		if cell.ValueStyle != nil {
			// Используем нашу функцию createStyle из styleService.go
			excelStyle := createStyle(*cell.ValueStyle)

			// Пропускаем пустые стили
			if isEmptyStyle(excelStyle) {
				continue
			}

			styleID, err := p.file.NewStyle(&excelStyle)
			if err != nil {
				return fmt.Errorf("failed to create style: %w", err)
			}

			if err := p.file.SetCellStyle(sheetName, coord, coord, styleID); err != nil {
				return fmt.Errorf("failed to set cell style: %w", err)
			}

			// Устанавливаем ширину столбца, если указана
			if cell.ValueStyle.Width > 0 {
				col, _, _ := excelize.CellNameToCoordinates(coord)
				colName, _ := excelize.ColumnNumberToName(col)
				if err := p.file.SetColWidth(sheetName, colName, colName, cell.ValueStyle.Width); err != nil {
					return fmt.Errorf("failed to set column width: %w", err)
				}
			}

			// Устанавливаем высоту строки, если указана
			if cell.ValueStyle.Height > 0 {
				_, row, _ := excelize.CellNameToCoordinates(coord)
				if err := p.file.SetRowHeight(sheetName, row, cell.ValueStyle.Height); err != nil {
					return fmt.Errorf("failed to set row height: %w", err)
				}
			}
		}
	}
	return nil
}

func (p *sheetProcessor) fillData(sheetName string, sheetData model.Sheet) error {
	// Заполняем данные ячеек
	for coord, cell := range sheetData.Table {
		if cell.Value != nil {
			if err := p.file.SetCellValue(sheetName, coord, *cell.Value); err != nil {
				return fmt.Errorf("failed to set cell %s: %w", coord, err)
			}
		}

		// Обработка FieldMap, если есть
		for _, field := range cell.FieldMap {
			if field.Value != nil {
				if err := p.file.SetCellValue(sheetName, coord, *field.Value); err != nil {
					return fmt.Errorf("failed to set field value for cell %s: %w", coord, err)
				}
			}
		}
	}

	return nil
}

// isEmptyStyle проверяет, является ли стиль пустым
func isEmptyStyle(style excelize.Style) bool {
	return style.Font == nil &&
		style.Alignment == nil &&
		style.Fill.Type == "" &&
		len(style.Border) == 0
}

func (p *sheetProcessor) setColumnWidths(sheetName string, sheetData model.Sheet) error {
	// Устанавливаем ширину столбцов
	widths := make(map[string]float64)

	// Собираем уникальные колонки
	columns := make(map[int]bool)
	for coord := range sheetData.Table {
		col, _, _ := excelize.CellNameToCoordinates(coord)
		columns[col] = true
	}

	// Устанавливаем стандартную ширину для всех колонок
	for col := range columns {
		colName, _ := excelize.ColumnNumberToName(col)
		widths[colName] = 15.0 // Стандартная ширина
	}

	// Применяем ширину колонок
	for colName, width := range widths {
		if err := p.file.SetColWidth(sheetName, colName, colName, width); err != nil {
			return fmt.Errorf("failed to set width for column %s: %w", colName, err)
		}
	}

	return nil
}

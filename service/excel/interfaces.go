package excel

import (
	"bytes"
	"excelExporter/model"
	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

// ExcelFile определяет интерфейс для работы с Excel файлами
type ExcelFile interface {
	// Basic cell operations
	SetCellValue(sheet, cell string, value interface{}) error
	SetCellStyle(sheet, hCell, vCell string, styleID int) error
	NewStyle(style *excelize.Style) (int, error)
	SetColWidth(sheet, startCol, endCol string, width float64) error
	SetRowHeight(sheet string, row int, height float64) error
	SetCellFormula(sheet, cell, formula string, opts ...excelize.FormulaOpts) error
	SetCellHyperLink(sheet, cell, link, linkType string, opts ...excelize.HyperlinkOpts) error
	AddPicture(sheet, cell, picture string, opts *excelize.GraphicOptions) error
	SetConditionalFormat(sheet, rangeRef string, formatSet []excelize.ConditionalFormatOptions) error
	ProtectSheet(sheet string, settings *excelize.SheetProtectionOptions) error
	MergeCell(sheet, hCell, vCell string) error

	// Sheet management
	NewSheet(sheet string) (int, error)
	GetSheetList() []string
	DeleteSheet(sheet string) error
	GetSheetIndex(sheet string) (int, error)
	SetActiveSheet(index int)

	// File operations
	SaveAs(name string, opts ...excelize.Options) error
	WriteToBuffer() (*bytes.Buffer, error)
	Close() error
}

// TaskProcessor обрабатывает задачи генерации листов
type TaskProcessor interface {
	ProcessTask(task *SheetTask) error
}

// WorkerPool управляет пулом воркеров
type WorkerPool interface {
	Start()
	Stop()
	Submit(task *SheetTask) error
}

// Generator генерирует Excel файлы
type Generator interface {
	GenerateFile(ctx *gin.Context, sheets []model.Sheet) ([]byte, string, error)
	Close() error
}

// Profiler управляет профилированием
type Profiler interface {
	StartProfile(cpuProfile, memProfile string) (func(), error)
}

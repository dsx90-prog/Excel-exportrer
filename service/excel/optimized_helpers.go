package excel

import (
	"bytes"
	"fmt"
	"sync"

	"github.com/xuri/excelize/v2"
)

// OptimizedGenerator provides optimized methods for Excel generation
type OptimizedGenerator struct {
	file   *excelize.File
	sheets map[string]*SheetOptimized
	mu     sync.Mutex
}

// NewOptimizedGenerator creates a new optimized Excel generator
func NewOptimizedGenerator() *OptimizedGenerator {
	return &OptimizedGenerator{
		file:   excelize.NewFile(),
		sheets: make(map[string]*SheetOptimized),
	}
}

// GetSheet returns an optimized sheet by name, creates if not exists
func (g *OptimizedGenerator) GetSheet(name string) (*SheetOptimized, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if sheet, exists := g.sheets[name]; exists {
		return sheet, nil
	}

	// Create new sheet
	_, err := g.file.NewSheet(name)
	if err != nil {
		return nil, fmt.Errorf("failed to create sheet %s: %w", name, err)
	}

	sheet := NewSheetOptimized(g.file, name)
	g.sheets[name] = sheet
	return sheet, nil
}

// Save saves the Excel file to a byte slice in a memory-efficient way
func (g *OptimizedGenerator) Save() ([]byte, error) {
	g.mu.Lock()
	defer g.mu.Unlock()

	// Use a buffer with a reasonable initial size (1MB)
	buf := bytes.NewBuffer(make([]byte, 0, 1024*1024))

	// Save directly to the buffer
	if err := g.file.Write(buf); err != nil {
		return nil, fmt.Errorf("failed to write to buffer: %w", err)
	}

	// Convert to byte slice and return
	return buf.Bytes(), nil
}

// Close releases resources
func (g *OptimizedGenerator) Close() error {
	return g.file.Close()
}

// SetActiveSheet sets the active sheet
func (g *OptimizedGenerator) SetActiveSheet(name string) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	index, err := g.file.GetSheetIndex(name)
	if err != nil {
		return fmt.Errorf("failed to get sheet index: %w", err)
	}

	g.file.SetActiveSheet(index)
	return nil
}

// SetDefaultFont sets the default font for the workbook
func (g *OptimizedGenerator) SetDefaultFont(fontName string, size float64) error {
	g.mu.Lock()
	defer g.mu.Unlock()

	g.file.SetDefaultFont(fontName)

	// Apply font size to the normal style
	styleID, err := g.file.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Size: size,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to create default style: %w", err)
	}

	// Apply to all sheets
	for _, sheet := range g.file.GetSheetList() {
		if err := g.file.SetCellStyle(sheet, "A1", "XFD1048576", styleID); err != nil {
			return fmt.Errorf("failed to apply default style to sheet %s: %w", sheet, err)
		}
	}

	return nil
}

// SetSheetRow writes a row to the specified sheet
func (g *OptimizedGenerator) SetSheetRow(sheetName string, row int, data []interface{}) error {
	sheet, err := g.GetSheet(sheetName)
	if err != nil {
		return err
	}

	cells := make(map[string]interface{}, len(data))
	for col, value := range data {
		cell, err := excelize.CoordinatesToCellName(col+1, row)
		if err != nil {
			return fmt.Errorf("failed to convert coordinates: %w", err)
		}
		cells[cell] = value
	}

	return sheet.SetBatchData(cells)
}

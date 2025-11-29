package excel

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/xuri/excelize/v2"
)

func TestSheetOptimized(t *testing.T) {
	// Create a new file
	file := excelize.NewFile()
	defer file.Close()

	// Create a new sheet
	sheetName := "TestSheet"
	file.NewSheet(sheetName)
	sheet := NewSheetOptimized(file, sheetName)

	// Test SetBatchData
	t.Run("SetBatchData", func(t *testing.T) {
		data := map[string]interface{}{
			"A1": "Test",
			"B1": 42,
			"C1": 3.14,
		}

		err := sheet.SetBatchData(data)
		assert.NoError(t, err)

		// Verify values
		for cell, expected := range data {
			value, err := file.GetCellValue(sheetName, cell)
			assert.NoError(t, err)
			assert.Equal(t, fmt.Sprint(expected), value)
		}
	})

	// Test SetBatchStyles
	t.Run("SetBatchStyles", func(t *testing.T) {
		styles := map[string]excelize.Style{
			"A1": {
				Font: &excelize.Font{
					Bold:   true,
					Italic: true,
					Color:  "FF0000",
				},
			},
			"B1": {
				Fill: excelize.Fill{
					Type:    "pattern",
					Pattern: 1,
					Color:   []string{"#E0EBF5"},
				},
			},
		}

		err := sheet.SetBatchStyles(styles)
		assert.NoError(t, err)

		// Verify styles
		for cell := range styles {
			_, err := file.GetCellStyle(sheetName, cell)
			assert.NoError(t, err)
		}
	})

	// Test SetColumnsWidth
	t.Run("SetColumnsWidth", func(t *testing.T) {
		widths := map[string]float64{
			"A": 20,
			"B": 30,
			"C": 15,
		}

		err := sheet.SetColumnsWidth(widths)
		assert.NoError(t, err)

		// Verify widths
		for col, expected := range widths {
			actual, err := file.GetColWidth(sheetName, col)
			assert.NoError(t, err)
			assert.InDelta(t, expected, actual, 0.1)
		}
	})

	// Test SetRowsHeight
	t.Run("SetRowsHeight", func(t *testing.T) {
		heights := map[int]float64{
			1: 25,
			2: 30,
			3: 35,
		}

		err := sheet.SetRowsHeight(heights)
		assert.NoError(t, err)

		// Verify heights
		for row, expected := range heights {
			height, err := file.GetRowHeight(sheetName, row)
			assert.NoError(t, err)
			assert.InDelta(t, expected, height, 0.1)
		}
	})

	// Test SetFormulas
	t.Run("SetFormulas", func(t *testing.T) {
		formulas := map[string]string{
			"D1": "SUM(A1:C1)",
			"D2": "AVERAGE(A1:C1)",
		}

		err := sheet.SetFormulas(formulas)
		assert.NoError(t, err)

		// Verify formulas
		for cell, expected := range formulas {
			formula, err := file.GetCellFormula(sheetName, cell)
			assert.NoError(t, err)
			assert.Equal(t, expected, formula)
		}
	})

	// Test SetHyperlinks
	t.Run("SetHyperlinks", func(t *testing.T) {
		links := map[string]string{
			"E1": "https://example.com",
			"E2": "https://google.com",
		}

		err := sheet.SetHyperlinks(links)
		assert.NoError(t, err)

		// Verify hyperlinks
		for cell, expected := range links {
			hasLink, link, err := file.GetCellHyperLink(sheetName, cell)
			assert.NoError(t, err)
			assert.True(t, hasLink, "Expected hyperlink in cell %s", cell)
			assert.Equal(t, expected, link, "Unexpected URL in cell %s", cell)
		}
	})

	// Test MergeCells
	t.Run("MergeCells", func(t *testing.T) {
		err := sheet.MergeCells("F1", "G1")
		assert.NoError(t, err)

		// Verify merge
		merged, err := file.GetMergeCells(sheetName)
		assert.NoError(t, err)
		assert.Len(t, merged, 1)
	})

	// Test ProtectSheet
	t.Run("ProtectSheet", func(t *testing.T) {
		err := sheet.ProtectSheet("password", map[string]bool{
			"select_locked_cells":   true,
			"select_unlocked_cells": true,
		})
		assert.NoError(t, err)

		// Verify protection by trying to unprotect with wrong password
		err = file.UnprotectSheet(sheetName, "wrong_password")
		assert.Error(t, err, "should not be able to unprotect with wrong password")

		// Unprotect with correct password
		err = file.UnprotectSheet(sheetName, "password")
		assert.NoError(t, err, "should unprotect with correct password")
	})

	// Test SetConditionalFormatting
	t.Run("SetConditionalFormatting", func(t *testing.T) {
		format := &excelize.Style{
			Font: &excelize.Font{
				Color: "#9A0511",
			},
			Fill: excelize.Fill{
				Type:    "pattern",
				Color:   []string{"#FEC7CE"},
				Pattern: 1,
			},
		}

		err := sheet.SetConditionalFormatting(format, "H1:H10")
		assert.NoError(t, err)

		// Verify conditional formatting
		// Note: excelize doesn't provide a direct way to get conditional formatting rules
		// So we'll just check that the function didn't return an error
	})
}

func TestOptimizedGenerator(t *testing.T) {
	t.Run("BasicOperations", func(t *testing.T) {
		// Create a new generator with a smaller initial size
		gen := NewOptimizedGenerator()
		defer gen.Close()

		// Test with a small amount of data
		t.Log("Testing with small dataset...")
		rowData := []interface{}{"A", "B", "C"}
		err := gen.SetSheetRow("Test", 1, rowData)
		assert.NoError(t, err)

		// Test Save with minimal data
		data, err := gen.Save()
		assert.NoError(t, err)
		assert.Greater(t, len(data), 1000, "Generated file should be at least 1KB")
	})

	t.Run("MemoryEfficientSave", func(t *testing.T) {
		gen := NewOptimizedGenerator()
		defer gen.Close()

		// Add minimal data
		err := gen.SetSheetRow("Test", 1, []interface{}{"Test", 123, true})
		assert.NoError(t, err)

		// Test Save with minimal data
		data, err := gen.Save()
		assert.NoError(t, err)
		assert.NotEmpty(t, data)

		// Force garbage collection to clean up
		runtime.GC()
	})
}

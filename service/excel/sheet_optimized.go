package excel

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"sync"

	"github.com/xuri/excelize/v2"
)

// SheetOptimized provides optimized methods for working with Excel sheets
type SheetOptimized struct {
	file      *excelize.File
	sheetName string
	mu        sync.Mutex
}

// NewSheetOptimized creates a new optimized sheet
func NewSheetOptimized(file *excelize.File, sheetName string) *SheetOptimized {
	return &SheetOptimized{
		file:      file,
		sheetName: sheetName,
	}
}

// optimizedStyleCache caches created styles to avoid recreation
var optimizedStyleCache = struct {
	sync.RWMutex
	styles map[uint64]int
}{
	styles: make(map[uint64]int),
}

// SetBatchData sets multiple cell values at once
func (s *SheetOptimized) SetBatchData(cells map[string]interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for cell, value := range cells {
		if err := s.file.SetCellValue(s.sheetName, cell, value); err != nil {
			return fmt.Errorf("failed to set cell %s value: %w", cell, err)
		}
	}
	return nil
}

// getStyleID returns a style ID from cache or creates a new one
func (s *SheetOptimized) getStyleID(style excelize.Style) (int, error) {
	// Create a hash of the style for caching
	hash := fnv.New64a()
	err := json.NewEncoder(hash).Encode(style)
	if err != nil {
		return 0, fmt.Errorf("failed to hash style: %w", err)
	}
	key := hash.Sum64()

	// Try to get style from cache
	optimizedStyleCache.RLock()
	if styleID, ok := optimizedStyleCache.styles[key]; ok {
		optimizedStyleCache.RUnlock()
		return styleID, nil
	}
	optimizedStyleCache.RUnlock()

	// Create new style
	styleID, err := s.file.NewStyle(&style)
	if err != nil {
		return 0, fmt.Errorf("failed to create style: %w", err)
	}

	// Save to cache
	optimizedStyleCache.Lock()
	optimizedStyleCache.styles[key] = styleID
	optimizedStyleCache.Unlock()

	return styleID, nil
}

// SetBatchStyles applies styles to multiple cells at once
func (s *SheetOptimized) SetBatchStyles(cellStyles map[string]excelize.Style) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	styleMap := make(map[int][]string) // styleID -> []cells

	// Group cells by style
	for cellAddr, style := range cellStyles {
		styleID, err := s.getStyleID(style)
		if err != nil {
			return fmt.Errorf("failed to get style ID for cell %s: %w", cellAddr, err)
		}
		styleMap[styleID] = append(styleMap[styleID], cellAddr)
	}

	// Apply styles in batches
	for styleID, cells := range styleMap {
		for _, cell := range cells {
			if err := s.file.SetCellStyle(s.sheetName, cell, cell, styleID); err != nil {
				return fmt.Errorf("failed to apply style to cell %s: %w", cell, err)
			}
		}
	}

	return nil
}

// SetColumnsWidth sets the width of multiple columns at once
func (s *SheetOptimized) SetColumnsWidth(columns map[string]float64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for col, width := range columns {
		if err := s.file.SetColWidth(s.sheetName, col, col, width); err != nil {
			return fmt.Errorf("failed to set width for column %s: %w", col, err)
		}
	}
	return nil
}

// SetRowsHeight sets the height of multiple rows at once
func (s *SheetOptimized) SetRowsHeight(rows map[int]float64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for row, height := range rows {
		if err := s.file.SetRowHeight(s.sheetName, row, height); err != nil {
			return fmt.Errorf("failed to set height for row %d: %w", row, err)
		}
	}
	return nil
}

// SetFormulas sets formulas for multiple cells at once
func (s *SheetOptimized) SetFormulas(formulas map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for cell, formula := range formulas {
		if err := s.file.SetCellFormula(s.sheetName, cell, formula); err != nil {
			return fmt.Errorf("failed to set formula for cell %s: %w", cell, err)
		}
	}
	return nil
}

// SetHyperlinks sets hyperlinks for multiple cells at once
func (s *SheetOptimized) SetHyperlinks(links map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for cell, link := range links {
		if err := s.file.SetCellHyperLink(s.sheetName, cell, link, "External"); err != nil {
			return fmt.Errorf("failed to set hyperlink for cell %s: %w", cell, err)
		}
	}
	return nil
}

// AddImages adds multiple images to the sheet
func (s *SheetOptimized) AddImages(images map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for cell, imgPath := range images {
		if err := s.file.AddPicture(s.sheetName, cell, imgPath, &excelize.GraphicOptions{
			OffsetX: 10,
			OffsetY: 10,
			ScaleX:  0.5,
			ScaleY:  0.5,
		}); err != nil {
			return fmt.Errorf("failed to add image to cell %s: %w", cell, err)
		}
	}
	return nil
}

// SetConditionalFormatting applies conditional formatting to ranges
func (s *SheetOptimized) SetConditionalFormatting(style *excelize.Style, ranges ...string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	styleID, err := s.file.NewStyle(style)
	if err != nil {
		return fmt.Errorf("failed to create conditional formatting style: %w", err)
	}

	formatRule := []excelize.ConditionalFormatOptions{
		{
			Type:     "cell",
			Criteria: ">",
			Format:   &styleID,
			Value:    "0",
		},
	}

	for _, rng := range ranges {
		if err := s.file.SetConditionalFormat(s.sheetName, rng, formatRule); err != nil {
			return fmt.Errorf("failed to apply conditional formatting to range %s: %w", rng, err)
		}
	}

	return nil
}

// ProtectSheet protects the sheet with a password
func (s *SheetOptimized) ProtectSheet(password string, settings map[string]bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Create protection options with default settings
	protect := &excelize.SheetProtectionOptions{
		Password:          password,
		EditScenarios:     false,
		SelectLockedCells: true,
	}

	// Apply custom settings if provided
	if settings != nil {
		if val, ok := settings["select_locked_cells"]; ok {
			protect.SelectLockedCells = val
		}
		if val, ok := settings["select_unlocked_cells"]; ok {
			protect.SelectUnlockedCells = val
		}
	}

	return s.file.ProtectSheet(s.sheetName, protect)
}

// MergeCells merges cells with overlap checking
func (s *SheetOptimized) MergeCells(hCell, vCell string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check for overlapping merged cells
	mergeCells, err := s.file.GetMergeCells(s.sheetName)
	if err != nil {
		return fmt.Errorf("failed to get merged cells: %w", err)
	}

	for _, mc := range mergeCells {
		if isOverlap(hCell, vCell, mc[0], mc[1]) {
			return fmt.Errorf("cell range %s:%s overlaps with existing merged cells", hCell, vCell)
		}
	}

	return s.file.MergeCell(s.sheetName, hCell, vCell)
}

// isOverlap checks if two cell ranges overlap
func isOverlap(h1, v1, h2, v2 string) bool {
	// Convert cell references to coordinates
	h1c, h1r, _ := excelize.CellNameToCoordinates(h1)
	v1c, v1r, _ := excelize.CellNameToCoordinates(v1)
	h2c, h2r, _ := excelize.CellNameToCoordinates(h2)
	v2c, v2r, _ := excelize.CellNameToCoordinates(v2)

	// Check for overlap
	return !(v1c < h2c || h1c > v2c || v1r < h2r || h1r > v2r)
}

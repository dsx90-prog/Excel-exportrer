package excel

import (
	"sync"

	"github.com/xuri/excelize/v2"
)

// ExcelFilePool manages a pool of excelize.File objects
var ExcelFilePool = &excelFilePool{
	pool: sync.Pool{
		New: func() interface{} {
			// Create a new Excel file with default settings
			f := excelize.NewFile()
			return f
		},
	},
}

type excelFilePool struct {
	pool sync.Pool
}

// Get returns an excelize.File from the pool or creates a new one if the pool is empty
func (p *excelFilePool) Get() *excelize.File {
	return p.pool.Get().(*excelize.File)
}

// Put returns an excelize.File to the pool for reuse
func (p *excelFilePool) Put(f *excelize.File) {
	if f != nil {
		// Reset the file state before returning to the pool
		sheets := f.GetSheetList()
		for i, name := range sheets {
			if i > 0 { // Keep the first sheet
				f.DeleteSheet(name)
			} else {
				// Clear all cells in the remaining sheet
				rows, _ := f.GetRows(name)
				for i := range rows {
					f.RemoveRow(name, i+1)
				}
			}
		}
		p.pool.Put(f)
	}
}

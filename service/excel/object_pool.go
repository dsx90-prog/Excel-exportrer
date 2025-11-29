package excel

import (
	"fmt"
	"github.com/xuri/excelize/v2"
	"sync"
)

// ObjectPool manages pools of frequently used objects
type ObjectPool struct {
	styleCache sync.Map
	sheetPool  sync.Pool
	cellPool   sync.Pool
	headerPool sync.Pool
	rowPool    sync.Pool
}

var globalPool = &ObjectPool{
	sheetPool: sync.Pool{
		New: func() interface{} {
			return &excelize.File{}
		},
	},
	cellPool: sync.Pool{
		New: func() interface{} {
			return make(map[string]interface{}, 100)
		},
	},
	headerPool: sync.Pool{
		New: func() interface{} {
			return make([]string, 0, 50)
		},
	},
	rowPool: sync.Pool{
		New: func() interface{} {
			return make([]interface{}, 0, 50)
		},
	},
}

// GetSheet returns a sheet from the pool or creates a new one
func (p *ObjectPool) GetSheet() *excelize.File {
	return p.sheetPool.Get().(*excelize.File)
}

// PutSheet returns a sheet to the pool
func (p *ObjectPool) PutSheet(sheet *excelize.File) {
	if sheet != nil {
		sheet.NewSheet("Sheet1") // Reset to default state
		p.sheetPool.Put(sheet)
	}
}

// GetCellMap returns a cell map from the pool
func (p *ObjectPool) GetCellMap() map[string]interface{} {
	return p.cellPool.Get().(map[string]interface{})
}

// PutCellMap returns a cell map to the pool
func (p *ObjectPool) PutCellMap(m map[string]interface{}) {
	if m != nil {
		for k := range m {
			delete(m, k)
		}
		p.cellPool.Put(m)
	}
}

// GetHeader returns a header slice from the pool
func (p *ObjectPool) GetHeader() []string {
	return p.headerPool.Get().([]string)
}

// PutHeader returns a header slice to the pool
func (p *ObjectPool) PutHeader(header []string) {
	if header != nil {
		header = header[:0] // Reset slice
		p.headerPool.Put(header)
	}
}

// GetRow returns a row slice from the pool
func (p *ObjectPool) GetRow() []interface{} {
	return p.rowPool.Get().([]interface{})
}

// PutRow returns a row slice to the pool
func (p *ObjectPool) PutRow(row []interface{}) {
	if row != nil {
		row = row[:0] // Reset slice
		p.rowPool.Put(row)
	}
}

// GetStyleID returns a style ID from cache or creates a new one
func (p *ObjectPool) GetStyleID(style excelize.Style) int {
	key := styleKey(style)
	if id, ok := p.styleCache.Load(key); ok {
		return id.(int)
	}
	return -1
}

// StoreStyleID stores a style ID in cache
func (p *ObjectPool) StoreStyleID(style excelize.Style, id int) {
	key := styleKey(style)
	p.styleCache.Store(key, id)
}

// Helper function to create a unique key for style
func styleKey(s excelize.Style) string {
	// This is a simplified version - in production, you might want to create
	// a more robust key generation based on the style properties
	return fmt.Sprintf("%v", s)
}

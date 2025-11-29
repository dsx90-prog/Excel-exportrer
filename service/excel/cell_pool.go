package excel

import "sync"

// CellPool manages a pool of CellData objects
var CellPool = &cellPool{
	pool: sync.Pool{
		New: func() interface{} {
			return &CellData{}
		},
	},
}

type cellPool struct {
	pool sync.Pool
}

// Get returns a CellData from the pool or creates a new one
func (p *cellPool) Get() *CellData {
	return p.pool.Get().(*CellData)
}

// Put returns a CellData to the pool for reuse
func (p *cellPool) Put(cell *CellData) {
	if cell != nil {
		cell.Reset()
		p.pool.Put(cell)
	}
}

package excel

import (
	"bytes"
	"sync"
)

// BufferPool manages a pool of bytes.Buffer objects
var BufferPool = &bufferPool{
	pool: sync.Pool{
		New: func() interface{} {
			return new(bytes.Buffer)
		},
	},
}

type bufferPool struct {
	pool sync.Pool
}

// Get returns a bytes.Buffer from the pool or creates a new one
func (p *bufferPool) Get() *bytes.Buffer {
	buf := p.pool.Get().(*bytes.Buffer)
	buf.Reset()
	return buf
}

// Put returns a bytes.Buffer to the pool for reuse
func (p *bufferPool) Put(buf *bytes.Buffer) {
	if buf != nil {
		buf.Reset()
		p.pool.Put(buf)
	}
}

// Package memory provides zero-allocation byte buffer pooling for high-throughput feeds.
package memory

import (
	"bytes"
	"sync"
)

// BufferPool implements a lock-free byte buffer pool backed by sync.Pool
// to reduce GC pressure during high-frequency WebSocket message bursts.
type BufferPool struct {
	pool sync.Pool
}

// NewBufferPool constructs a BufferPool pre-sized to 4KB capacity per buffer.
func NewBufferPool() *BufferPool {
	return &BufferPool{
		pool: sync.Pool{
			New: func() any {
				b := make([]byte, 0, 4096)
				return bytes.NewBuffer(b)
			},
		},
	}
}

// Acquire returns a reusable 4KB-backed bytes.Buffer from the pool.
func (p *BufferPool) Acquire() *bytes.Buffer {
	return p.pool.Get().(*bytes.Buffer)
}

// Release clears the buffer while retaining its underlying slice capacity.
func (p *BufferPool) Release(b *bytes.Buffer) {
	if b != nil {
		b.Reset()
		p.pool.Put(b)
	}
}

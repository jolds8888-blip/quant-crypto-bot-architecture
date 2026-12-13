package memory

import "testing"

func TestBufferPoolReuseAndReset(t *testing.T) {
	pool := NewBufferPool()
	buf := pool.Acquire()
	if buf.Cap() < 4096 {
		t.Fatalf("expected capacity >= 4096, got %d", buf.Cap())
	}
	buf.WriteString("BTCUSDT:95000.50")
	pool.Release(buf)

	reused := pool.Acquire()
	if reused.Len() != 0 {
		t.Fatalf("expected reset buffer length 0, got %d", reused.Len())
	}
	pool.Release(reused)
}

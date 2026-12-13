// Package risk enforces deterministic pre-trade safety limits outside the Python strategy layer.
package risk

import (
	"errors"
	"sync"
	"time"
)

var (
	ErrCircuitTripped = errors.New("risk: circuit breaker tripped")
	ErrRateLimited    = errors.New("risk: order rate cap exceeded")
)

// CircuitBreaker tracks drawdown and rolling order frequency before orders hit exchanges.
type CircuitBreaker struct {
	mu             sync.Mutex
	maxDrawdownPct float64
	maxOrdersPerS  int
	tripped        bool
	windowStart    time.Time
	windowCount    int
}

// NewCircuitBreaker constructs a pre-trade execution guard.
func NewCircuitBreaker(maxDrawdownPct float64, maxOrdersPerSec int) *CircuitBreaker {
	return &CircuitBreaker{
		maxDrawdownPct: maxDrawdownPct,
		maxOrdersPerS:  maxOrdersPerSec,
		windowStart:    time.Now(),
	}
}

// CheckOrder validates drawdown & rolling throughput atomically before dispatching an order.
func (cb *CircuitBreaker) CheckOrder(currentDrawdownPct float64) error {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if currentDrawdownPct >= cb.maxDrawdownPct {
		cb.tripped = true
	}
	if cb.tripped {
		return ErrCircuitTripped
	}

	now := time.Now()
	if now.Sub(cb.windowStart) >= time.Second {
		cb.windowStart = now
		cb.windowCount = 0
	}
	if cb.maxOrdersPerS > 0 && cb.windowCount >= cb.maxOrdersPerS {
		return ErrRateLimited
	}
	cb.windowCount++
	return nil
}

// Reset restores trading after operator inspection.
func (cb *CircuitBreaker) Reset() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.tripped = false
	cb.windowCount = 0
}

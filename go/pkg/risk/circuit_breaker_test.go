package risk

import (
	"errors"
	"testing"
)

func TestCircuitBreakerTripsAndRateLimits(t *testing.T) {
	cb := NewCircuitBreaker(2.5, 2)

	if err := cb.CheckOrder(0.5); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := cb.CheckOrder(0.8); err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if err := cb.CheckOrder(0.8); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("expected ErrRateLimited, got %v", err)
	}
	if err := cb.CheckOrder(3.0); !errors.Is(err, ErrCircuitTripped) {
		t.Fatalf("expected ErrCircuitTripped, got %v", err)
	}
	cb.Reset()
	if err := cb.CheckOrder(0.1); err != nil {
		t.Fatalf("expected clean reset, got %v", err)
	}
}

package concurrency

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
)

func TestDispatcherProcessesJobsAndErrors(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	jobs := make(chan int, 8)
	for i := 1; i <= 8; i++ {
		jobs <- i
	}
	close(jobs)

	var processed atomic.Int32
	errCh := Dispatcher(ctx, jobs, 4, func(v int) error {
		processed.Add(1)
		if v == 5 {
			return errors.New("synthetic order error")
		}
		return nil
	})

	errCount := 0
	for err := range errCh {
		if err != nil {
			errCount++
		}
	}
	if processed.Load() != 8 {
		t.Fatalf("expected 8 jobs processed, got %d", processed.Load())
	}
	if errCount != 1 {
		t.Fatalf("expected 1 error, got %d", errCount)
	}
}

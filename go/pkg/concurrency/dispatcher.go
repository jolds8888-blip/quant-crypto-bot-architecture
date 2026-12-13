// Package concurrency implements bounded generic worker dispatching with graceful cancellation.
package concurrency

import (
	"context"
	"sync"
)

// Dispatcher manages a bounded pool of generic background workers reading from jobs.
func Dispatcher[T any](ctx context.Context, jobs <-chan T, numWorkers int, process func(T) error) <-chan error {
	if numWorkers < 1 {
		numWorkers = 1
	}
	errCh := make(chan error, numWorkers)
	var wg sync.WaitGroup

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-jobs:
					if !ok {
						return
					}
					if err := process(job); err != nil {
						select {
						case errCh <- err:
						case <-ctx.Done():
							return
						}
					}
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(errCh)
	}()

	return errCh
}

// Command exec-gateway demonstrates zero-alloc buffer pooling, generic worker fan-out,
// and pre-trade circuit breaking on concurrent order bursts.
package main

import (
	"context"
	"flag"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/jolds8888-blip/quant-crypto-bot-architecture/pkg/concurrency"
	"github.com/jolds8888-blip/quant-crypto-bot-architecture/pkg/memory"
	"github.com/jolds8888-blip/quant-crypto-bot-architecture/pkg/risk"
)

type orderTick struct {
	Seq    int
	Symbol string
	Price  int64
}

func main() {
	events := flag.Int("events", 50000, "Number of simulated order ticks to dispatch")
	workers := flag.Int("workers", 8, "Number of concurrent Go execution workers")
	flag.Parse()

	pool := memory.NewBufferPool()
	guard := risk.NewCircuitBreaker(5.0, *events+1)

	jobs := make(chan orderTick, 1024)
	var processed atomic.Int64
	start := time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	errCh := concurrency.Dispatcher(ctx, jobs, *workers, func(tk orderTick) error {
		if err := guard.CheckOrder(0.4); err != nil {
			return err
		}
		buf := pool.Acquire()
		fmt.Fprintf(buf, "%s|%d|%d", tk.Symbol, tk.Seq, tk.Price)
		_ = buf.Bytes()
		pool.Release(buf)
		processed.Add(1)
		return nil
	})

	go func() {
		for i := 0; i < *events; i++ {
			jobs <- orderTick{Seq: i, Symbol: "BTCUSDT", Price: 9500000 + int64(i%25)}
		}
		close(jobs)
	}()

	errCount := 0
	for err := range errCh {
		if err != nil {
			errCount++
		}
	}

	elapsed := time.Since(start)
	nsPerOp := int64(0)
	if count := processed.Load(); count > 0 {
		nsPerOp = elapsed.Nanoseconds() / count
	}
	fmt.Printf(
		"[go-exec-gateway] events=%d workers=%d elapsed=%s ns_per_op=%d errors=%d\n",
		processed.Load(), *workers, elapsed.Round(time.Microsecond), nsPerOp, errCount,
	)
}

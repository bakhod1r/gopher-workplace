// Package siblingcancel — Gopher Workplace challenge.
package siblingcancel

import (
	"context"
	"sync"
)

// RunAll runs one worker per shard and reports the first error any of them
// returned, nil if they all succeeded.
//
// The result of the whole operation is decided by the first failure: once one
// shard cannot answer, the response is an error whatever the others find. Their
// work is therefore worthless from that instant, and they are holding
// connections and CPU that the retry — which is already on its way — will need.
//
// Examples:
//
//	shard 3 fails immediately  => RunAll returns that error and the rest stop
func RunAll(ctx context.Context, shards int, work func(ctx context.Context, shard int) error) error {
	// CHANGE CODE BELOW THIS LINE
	// runCtx bounds the shard workers; stop is called once, by the shard that
	// records the first error.
	runCtx := ctx
	stop := func() {}
	// CHANGE CODE ABOVE THIS LINE

	var (
		mu    sync.Mutex
		first error
	)

	var wg sync.WaitGroup
	for shard := 0; shard < shards; shard++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			if err := work(runCtx, shard); err != nil {
				mu.Lock()
				if first == nil {
					first = err
					stop()
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	return first
}

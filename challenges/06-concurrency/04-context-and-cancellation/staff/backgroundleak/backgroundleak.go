// Package backgroundleak — Gopher Workplace challenge.
package backgroundleak

import (
	"context"
	"sync"
	"time"
)

// Fanout runs one worker per shard, each with its own per-shard timeout on top
// of the request's own deadline, and returns once every worker has finished.
//
// The request's cancellation is the outer bound: when the caller gives up — the
// client hung up, the deadline passed, a sibling failed — every shard worker
// must stop. A worker that outlives its request keeps a database connection and
// a result buffer alive with nobody to hand them to.
func Fanout(ctx context.Context, shards int, perShard time.Duration, work func(ctx context.Context, shard int)) {
	var wg sync.WaitGroup

	for shard := 0; shard < shards; shard++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			// CHANGE CODE BELOW THIS LINE
			shardCtx, cancel := context.WithTimeout(context.Background(), perShard)
			// CHANGE CODE ABOVE THIS LINE
			defer cancel()

			work(shardCtx, shard)
		}()
	}

	wg.Wait()
}

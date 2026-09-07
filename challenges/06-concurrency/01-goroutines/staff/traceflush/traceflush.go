// Package traceflush — Gopher Workplace challenge.
package traceflush

import "sync"

// Span is one finished trace span flushed by a shard.
type Span struct {
	Shard int
	ID    int
}

// Flush starts one flusher goroutine per shard, each emitting perShard spans
// into the returned channel, and closes that channel once — after the last
// flusher has finished. The collector consumes it with `for range`, so the
// close is what tells it the trace is complete; without it the collector waits
// forever holding the export buffer.
//
// Examples:
//
//	ch := Flush(4, 10); count(ch)  => 40, and the range loop ends
func Flush(shards, perShard int) <-chan Span {
	out := make(chan Span)

	var wg sync.WaitGroup
	for shard := 0; shard < shards; shard++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := 0; id < perShard; id++ {
				out <- Span{Shard: shard, ID: id}
			}
		}()
	}

	// CHANGE CODE BELOW THIS LINE
	go func() {
		wg.Wait()
	}()
	// CHANGE CODE ABOVE THIS LINE

	return out
}

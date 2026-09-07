# Clickstream Resequencer

## Intuition

The pool already does the hard part: it tags every result with the position the event had in the stream. The collector throws that tag away and appends results in arrival order, which is whatever nine workers happened to finish first.

Rebuilding order is a small buffer and a counter: keep the next sequence you owe downstream, park anything that arrives early, and flush as long as the next one is present.

## Approach

1. Keep `next := 0` and `pending := map[int]string{}` in the collector.
2. On each arrival, store `pending[r.seq] = r.record`.
3. Then loop: while `pending[next]` exists, `deliver` it, append the result, `delete` it, and increment `next`.
4. Keep ranging `results` to the close, so no worker is left blocked and the buffer is fully flushed.

## Solution

```go
// Package orderedresequence — Gopher Workplace challenge.
package orderedresequence

import "sync"

// EnrichStream enriches a clickstream on a pool of workers but delivers
// downstream in strict stream order: deliver is called exactly once per event,
// from a single goroutine, in the order the events arrived.
//
// The pool finishes out of order, so the collector has to hold early arrivals
// until the event they are waiting behind shows up.
//
// Examples:
//
//	EnrichStream(["a" "b"], 4, enrich, deliver) => ["out:a+geo" "out:b+geo"]
//	EnrichStream(["a"], 4, enrich, deliver)     => ["out:a+geo"]
//	EnrichStream(nil, 4, enrich, deliver)       => []
func EnrichStream(events []string, workers int, enrich func(string) string, deliver func(string) string) []string {
	if len(events) == 0 {
		return []string{}
	}
	if workers < 1 {
		workers = 1
	}

	type result struct {
		seq    int
		record string
	}

	jobs := make(chan int)
	go func() {
		defer close(jobs)
		for i := range events {
			jobs <- i
		}
	}()

	results := make(chan result)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				results <- result{seq: i, record: enrich(events[i])}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	out := make([]string, 0, len(events))
	pending := make(map[int]string)
	next := 0
	for r := range results {
		pending[r.seq] = r.record
		for {
			record, ok := pending[next]
			if !ok {
				break
			}
			out = append(out, deliver(record))
			delete(pending, next)
			next++
		}
	}

	return out
}
```

## Walkthrough

- `single_worker` passes in both versions — one worker completes in order by construction, which is why a pool size of one is useless as a test of ordering.
- `TestEnrichStreamDeliversInStreamOrder` runs 900 events through nine workers and checks both the returned slice and the arguments `deliver` actually received. The broken version fails on the first inversion and prints the position.
- Trace three arrivals — 3, 1, then 0: sequence 3 is parked, 1 joins it, and when 0 arrives the inner loop delivers 0 and 1 and stops at 2, which is still being enriched. `deliver` therefore sees a strictly increasing sequence.
- Because the collector is a single goroutine, `deliver` needs no lock and the test's unguarded `delivered` slice is race-free — which `-race` confirms.

## Pitfalls

- Collecting into `out[r.seq]` and delivering after the loop: correct order, but nothing is delivered until the whole stream is enriched, which defeats streaming.
- Forgetting `delete(pending, next)`: the buffer grows to the size of the stream instead of the in-flight window.
- Breaking out of the collector loop early: workers stay blocked on their sends and leak.
- Sorting the results at the end instead: it fixes the returned slice and leaves `deliver` — the thing downstream actually observes — scrambled.

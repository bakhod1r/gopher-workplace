# Metric Flush

## Intuition

The buggy exporter is *correct*: every sample reaches the sink, the total is right, and there is no race. It is also unusable, because its memory is a function of how long the process has been running. Against a bounded slice in a unit test that is invisible; against a live metrics feed it is an OOM kill with a graph that only ever goes up.

This is the difference between "passes" and "holds at scale". `batchSize` exists to make the exporter's working set constant, and the consumer has to actually honour it: fill a batch, hand it over, reset, repeat.

The subtlety worth keeping is `pending = pending[:0]`. Length goes to zero, capacity stays, and the same backing array is refilled — so the steady state allocates nothing at all. That is safe here precisely because `flush` is synchronous and done with the slice before the next `append`; if the sink kept the slice, this reuse would be the aliasing bug from another puzzle in this topic.

## Approach

1. Allocate `pending` with capacity `batchSize`, not `len(samples)`.
2. Append each sample; when `len(pending) == batchSize`, flush it and reset with `pending[:0]`.
3. After the range ends, flush whatever is left if it is non-empty.
4. Accumulate the sink's return values into the total.

## Solution

```go
// Package metricflush — Gopher Workplace challenge.
package metricflush

import "sync"

// ExportSamples fans samples out to workers goroutines, collects them on one
// consumer and writes them to the sink in fixed-size batches. The exporter runs
// against a live metrics stream, so its memory must be bounded by batchSize,
// never by how many samples pass through.
//
// It returns the number of samples the sink accepted.
//
// Examples:
//
//	ExportSamples(make([]float64, 10), 2, 4, flush) => 10  (3 batches: 4, 4, 2)
//	ExportSamples(nil, 4, 100, flush)               => 0
//	ExportSamples(samples, 4, 0, flush)             => 0
func ExportSamples(samples []float64, workers, batchSize int, flush func([]float64) int) int {
	if len(samples) == 0 || workers <= 0 || batchSize <= 0 {
		return 0
	}

	stream := make(chan float64, workers)
	var wg sync.WaitGroup

	chunk := (len(samples) + workers - 1) / workers
	for start := 0; start < len(samples); start += chunk {
		end := start + chunk
		if end > len(samples) {
			end = len(samples)
		}

		wg.Add(1)
		go func(part []float64) {
			defer wg.Done()
			for _, sample := range part {
				stream <- sample
			}
		}(samples[start:end])
	}
	go func() {
		wg.Wait()
		close(stream)
	}()

	flushed := 0
	pending := make([]float64, 0, batchSize)
	for sample := range stream {
		pending = append(pending, sample)
		if len(pending) == batchSize {
			flushed += flush(pending)
			pending = pending[:0]
		}
	}
	if len(pending) > 0 {
		flushed += flush(pending)
	}

	return flushed
}
```

## Walkthrough

- `exact_multiple` and `partial_last_batch` are the shape tests: 8 samples in batches of 4 is two flushes, 10 samples is three, and the last one carries the remainder. The buggy version calls `flush` once in both cases and is caught immediately by the call count.
- `TestExportSamplesStaysBounded` pushes 500,000 samples through with `batchSize` 1,000. The sink records the largest batch it was handed; the buggy exporter hands it all 500,000 at once, which is the memory bug made observable.
- The fan-in half of the function is already correct and stays untouched: producers send, one closer goroutine waits and closes, and the consumer ranges until the stream ends. That is the idiom the previous puzzles in this topic build up to.
- After the fix the peak working set is `batchSize` floats plus the channel's small buffer, whatever the length of the stream.

## Pitfalls

- Flushing with `len(pending) >= batchSize` but forgetting the reset — the batch grows forever and every flush re-sends everything.
- Resetting with `pending = nil` or a fresh `make`: correct, but it allocates a new array per batch instead of reusing one.
- Dropping the trailing partial batch. The total then quietly comes up short by up to `batchSize` samples, which looks like a lossy sink rather than a bug here.
- Making the channel `len(samples)` deep "so the producers never block". That reintroduces exactly the unbounded buffer you just removed, one layer down.
- Assuming a correctness test would have caught this. It reported the right number the whole time.

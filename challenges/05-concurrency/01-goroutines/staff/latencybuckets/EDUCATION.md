# Latency Buckets

## Intuition

`histogram[latency%buckets]++` is a read-modify-write of shared memory. With sixteen buckets and thirty-two workers, collisions are not rare — they are the normal case. Two workers read the same count, both add one, both store, and one sample vanishes. The histogram is therefore always a little short, and a histogram that is short at the tail is exactly what makes a p99 look better than reality.

Making the increment atomic fixes correctness and leaves a performance problem behind that is worth knowing about at this level: sixteen adjacent `int64` counters occupy two 64-byte cache lines, so every atomic increment invalidates that line on every other core. That is *false sharing* — the workers are not sharing data, only cache lines, and the hardware cannot tell the difference.

Private state solves both. Each worker bins into its own histogram — a few hundred bytes on its own stack — and the results are merged once at the end.

## Approach

1. Allocate a `local := make([]int64, buckets)` inside the goroutine.
2. Bin the worker's whole slice into it with no synchronisation at all.
3. Merge under a mutex once: `buckets` additions per worker.
4. `wg.Wait()` orders every merge before the caller reads the histogram.

## Solution

```go
// Package latencybuckets — Gopher Workplace challenge.
package latencybuckets

import "sync"

// BuildHistogram bins request latencies into buckets, sharing the work across
// workers goroutines. The histogram feeds the latency SLO dashboard, so every
// sample has to land in exactly one bucket.
//
// Examples:
//
//	BuildHistogram([]int{0, 1, 1}, 2, 1) => [1 2]
//	BuildHistogram(nil, 4, 4)            => []
//	BuildHistogram(samples, 0, 4)        => []
func BuildHistogram(latencies []int, buckets, workers int) []int64 {
	if len(latencies) == 0 || buckets <= 0 || workers <= 0 {
		return nil
	}

	histogram := make([]int64, buckets)
	var mu sync.Mutex
	var wg sync.WaitGroup

	chunk := (len(latencies) + workers - 1) / workers
	for start := 0; start < len(latencies); start += chunk {
		end := start + chunk
		if end > len(latencies) {
			end = len(latencies)
		}

		wg.Add(1)
		go func(part []int) {
			defer wg.Done()
			local := make([]int64, buckets)
			for _, latency := range part {
				local[latency%buckets]++
			}
			mu.Lock()
			for i, count := range local {
				histogram[i] += count
			}
			mu.Unlock()
		}(latencies[start:end])
	}

	wg.Wait()
	return histogram
}
```

## Walkthrough

- `single_worker` bins 1,000 samples correctly with the bug in place — one goroutine incrementing its own counters is sequential code.
- `TestBuildHistogramUnderLoad` bins 500,000 samples into 16 buckets with up to 32 workers. The total comes back short, and the per-bucket assertion shows the loss spread across every bucket. Under `-race` the detector reports the concurrent writes first.
- The fix keeps the hot loop entirely private: no atomics, no lock, no cache line shared with another core. The shared histogram is touched `buckets` times per worker, at the very end.
- The merge is under a mutex rather than atomics because it happens 32 times in the whole run; the simpler primitive is the right one at that frequency.

## Pitfalls

- `atomic.AddInt64(&histogram[i], 1)` in the hot loop. Correct, and every increment now contends on one of two cache lines — the parallel version can end up slower than the sequential one.
- Taking a mutex per sample: same outcome, more of it.
- Padding the buckets to a cache line each to defeat false sharing. It works and it is the right tool for a long-lived shared counter array — but for a batch job, private accumulation is simpler and strictly faster.
- Pre-sizing or aligning the shared slice and assuming that makes concurrent `++` safe. Neither has anything to do with the missing happens-before edge.
- Merging without a lock because "each worker adds to a different index" — the merge writes *every* index, so all the workers collide.

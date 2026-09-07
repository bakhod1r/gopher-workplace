# Session Token Index

## Intuition

A Go map is a hash table with no internal locking, and writing one from two goroutines corrupts it. The runtime does not let that happen quietly: it detects concurrent map writes and aborts the process with `fatal error: concurrent map writes` — not a panic, so no `recover` can save the request.

The mutex is already in the function, guarding a counter nobody reads. The map, which is the whole output, is written bare.

## Approach

1. Take `mu` around the map write, and release it immediately afterwards.
2. Keep `resolve(tok)` outside the critical section: it is the slow call, and locking it would serialise the eight workers into one.
3. The counter's own critical section can stay as it is, or be merged with this one — the version below keeps the diff inside the planted region.

## Solution

```go
// Package sessionmapwrite — Gopher Workplace challenge.
package sessionmapwrite

import "sync"

// BuildIndex resolves every session token to its account on a pool of workers
// and returns the token-to-account index.
//
// The index map is shared by all of the workers.
//
// Examples:
//
//	BuildIndex(["t1" "t2"], 2, resolve) => {"t1":"acct:t1" "t2":"acct:t2"}
//	BuildIndex(["t1"], 4, resolve)      => {"t1":"acct:t1"}
//	BuildIndex(nil, 2, resolve)         => {}
func BuildIndex(tokens []string, workers int, resolve func(token string) string) map[string]string {
	index := make(map[string]string, len(tokens))
	if len(tokens) == 0 {
		return index
	}
	if workers < 1 {
		workers = 1
	}

	var mu sync.Mutex
	resolved := 0

	jobs := make(chan string)
	go func() {
		defer close(jobs)
		for _, tok := range tokens {
			jobs <- tok
		}
	}()

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for tok := range jobs {
				account := resolve(tok)

				mu.Lock()
				index[tok] = account
				mu.Unlock()

				mu.Lock()
				resolved++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	_ = resolved
	return index
}
```

## Walkthrough

- The small table cases pass: two or three tokens rarely put two workers inside the map at the same instant, and `-race` needs an actual overlap to report one.
- `TestBuildIndexUnderLoad` resolves 4 000 tokens across eight workers. Under `-race` the detector reports the unsynchronised map write with both stacks; without it, the runtime's own check fires and the test binary dies with `fatal error: concurrent map writes`.
- With the lock, the write is a few nanoseconds against a lookup that dominates, so the pool keeps essentially all of its parallelism.
- Reading the map after `wg.Wait()` needs no lock: the wait is the happens-before edge that publishes every worker's writes to the caller.

## Pitfalls

- Holding the lock across `resolve`: correct, and the eight workers now run one at a time.
- Reaching for `sync.Map` because it is "the concurrent one": it fits caches with disjoint key sets, and here it buys nothing over a mutex while making the code harder to read.
- Pre-sizing the map with `make(..., len(tokens))` and assuming that makes writes safe: capacity has nothing to do with concurrency.
- Giving each worker its own map and merging at the end: also correct, more allocation, and a merge step to get wrong.

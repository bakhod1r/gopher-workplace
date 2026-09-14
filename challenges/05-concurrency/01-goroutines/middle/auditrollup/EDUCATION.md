# Audit Roll-Up

## Intuition

There are two ways to count in parallel. One shared counter with a lock means every single event pays for synchronisation. One counter per worker means synchronisation happens once per worker, at the end. With a million events and eight shards, that is eight lock acquisitions instead of a million — this is the map-reduce shape in miniature.

## Approach

1. Handle the empty input and normalise `shards` into `[1, len(events)]`.
2. Compute `size` by rounding the division up so `shards` chunks cover the slice.
3. For each shard, slice `events[lo:hi]` and hand that chunk to a goroutine.
4. The goroutine builds a local map and stores it in `partials[s]` — its own slot.
5. After `wg.Wait()`, fold all the partials into `total`.

## Solution

```go
// Package auditrollup — Gopher Workplace challenge.
package auditrollup

import "sync"

func RollUp(events []string, shards int, classify func(event string) string) map[string]int {
	total := map[string]int{}
	if len(events) == 0 {
		return total
	}
	if shards <= 0 {
		shards = 1
	}
	if shards > len(events) {
		shards = len(events)
	}

	size := (len(events) + shards - 1) / shards
	partials := make([]map[string]int, shards)
	var wg sync.WaitGroup
	for s := 0; s < shards; s++ {
		lo := s * size
		if lo >= len(events) {
			continue
		}
		hi := lo + size
		if hi > len(events) {
			hi = len(events)
		}
		wg.Add(1)
		go func(s int, chunk []string) {
			defer wg.Done()
			local := map[string]int{}
			for _, e := range chunk {
				local[classify(e)]++
			}
			partials[s] = local
		}(s, events[lo:hi])
	}
	wg.Wait()

	for _, local := range partials {
		for status, n := range local {
			total[status] += n
		}
	}
	return total
}
```

## Walkthrough

- `uneven_split` has five events over two shards: chunks of 3 and 2, and the merge adds `ok` from both.
- `more_shards_than_events` clamps to one shard, so no goroutine is handed an empty chunk.
- `shards_zero_defaults_to_one` documents the contract: a zero is a caller mistake, not an instruction to do nothing.
- A nil entry in `partials` (from a shard that was skipped) ranges over zero pairs, so the merge tolerates it.
- The call count proves the chunks tile the input exactly — no event counted twice, none dropped.

## Pitfalls

- One shared map plus a mutex: correct, but it serialises the hot loop the sharding was meant to parallelise.
- Writing into one map from several goroutines without a lock — `fatal error: concurrent map writes`, unrecoverable.
- Computing `size` with plain integer division, which loses the tail events when the split is uneven.
- Capturing `lo`/`hi` from the loop instead of passing the chunk in, so several goroutines read the same window.

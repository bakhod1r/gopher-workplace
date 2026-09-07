# Fraud Scanner

## Intuition

Most fan-outs pay for ordering after the fact, with a sort or a per-index slot. A contiguous split pays for it up front: shard 0 holds the first window of the batch, shard 1 the next, and gluing the shard outputs together in shard order rebuilds the original order for free — even though each shard produced a variable number of results.

## Approach

1. Guard the empty input, then clamp `shards` into `[1, len(amounts)]`.
2. `size := (len(amounts) + shards - 1) / shards` and slice `amounts[lo:hi]` per shard, clamping `hi`.
3. Each goroutine appends its flagged amounts to a local slice and stores it in `parts[s]`.
4. `wg.Wait()`.
5. Concatenate `parts` in index order into the result.

## Solution

```go
// Package fraudscanner — Gopher Workplace challenge.
package fraudscanner

import "sync"

func FlagSuspicious(amounts []int, shards int, score func(amount int) int) []int {
	flagged := []int{}
	if len(amounts) == 0 {
		return flagged
	}
	if shards <= 0 {
		shards = 1
	}
	if shards > len(amounts) {
		shards = len(amounts)
	}

	size := (len(amounts) + shards - 1) / shards
	parts := make([][]int, shards)
	var wg sync.WaitGroup
	for s := 0; s < shards; s++ {
		lo := s * size
		if lo >= len(amounts) {
			continue
		}
		hi := lo + size
		if hi > len(amounts) {
			hi = len(amounts)
		}
		wg.Add(1)
		go func(s int, chunk []int) {
			defer wg.Done()
			var local []int
			for _, amount := range chunk {
				if score(amount) > 0 {
					local = append(local, amount)
				}
			}
			parts[s] = local
		}(s, amounts[lo:hi])
	}
	wg.Wait()

	for _, part := range parts {
		flagged = append(flagged, part...)
	}
	return flagged
}
```

## Walkthrough

- `order_preserved_across_shards` splits `[900 10 800]` and `[20 700]`; shard 0 contributes `[900 800]`, shard 1 `[700]`, and the concatenation is batch order.
- `none_flagged` leaves every `parts[s]` nil; appending a nil slice adds nothing, so the empty literal survives.
- `more_shards_than_amounts` clamps to a single shard rather than creating empty windows.
- `single_shard` is the sequential baseline and must produce the identical answer — a good sanity check while developing.
- The call count equals `len(amounts)` in every case, proving the windows tile the batch exactly.

## Pitfalls

- Appending into one shared slice under a mutex: the results then land in completion order and the reviewer's listing no longer lines up.
- `size := len(amounts) / shards`, which drops the tail when the split is uneven.
- Passing `lo`/`hi` into the goroutine and re-slicing there — fine, but capturing them from the loop without passing is the classic bug.
- Reading `parts` before `wg.Wait()`, which concatenates nils and silently under-reports fraud.

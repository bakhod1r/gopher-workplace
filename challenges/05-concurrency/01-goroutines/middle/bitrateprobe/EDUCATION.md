# Bitrate Probe

## Intuition

Parallelism belongs to the expensive part — the measurement. The comparison is a nanosecond of arithmetic, so running it concurrently buys nothing and costs determinism: a lock-protected `if rate > best` picks whichever goroutine arrived first when two rates are equal. Collect, then decide.

## Approach

1. Guard the empty case so the function returns `""` without touching a `WaitGroup`.
2. `rates := make([]int, len(variants))`, one goroutine per variant writing its own slot.
3. `wg.Wait()` — this is the happens-before edge that makes all the slots readable.
4. Walk the slice from index 1, keeping `best`: strictly greater rate wins; equal rate with a smaller name wins.
5. Return `variants[best]`.

## Solution

```go
// Package bitrateprobe — Gopher Workplace challenge.
package bitrateprobe

import "sync"

func BestVariant(variants []string, measure func(variant string) int) string {
	if len(variants) == 0 {
		return ""
	}
	rates := make([]int, len(variants))
	var wg sync.WaitGroup
	for i, v := range variants {
		wg.Add(1)
		go func(i int, v string) {
			defer wg.Done()
			rates[i] = measure(v)
		}(i, v)
	}
	wg.Wait()

	best := 0
	for i := 1; i < len(variants); i++ {
		switch {
		case rates[i] > rates[best]:
			best = i
		case rates[i] == rates[best] && variants[i] < variants[best]:
			best = i
		}
	}
	return variants[best]
}
```

## Walkthrough

- `clear_winner` needs no tie rule; 6000 beats everything.
- `tie_breaks_lexicographically` has two 4000s and returns `1080p` because `"1080p" < "720p"` as strings — digits sort before the `7`.
- `all_equal` starts at `c` and walks down to `a`, showing the tie rule applied twice.
- `negative_measurements` proves the reduction starts from index 0 rather than from a zero-valued `best` rate — otherwise a negative maximum would lose to a phantom 0.
- `no_variants` short-circuits, which is also what keeps `variants[best]` from panicking.

## Pitfalls

- Initialising `bestRate := 0` instead of seeding from element 0 — every negative measurement then loses to nothing.
- Reducing inside the goroutines under a mutex: races are gone, determinism is not.
- `>=` in the first case, which silently flips the tie rule to "last one wins".
- Reading `rates` before `wg.Wait()`, which the race detector reports immediately.

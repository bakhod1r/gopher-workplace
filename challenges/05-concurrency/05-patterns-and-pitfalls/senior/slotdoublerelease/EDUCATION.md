# Image Resize Slot Pool

## Intuition

The token count *is* the limit. `defer func() { pool <- slot }()` already guarantees one return on every exit path, so the extra `pool <- slot` on the error path returns the same token twice — and because the buffer has headroom, that second send does not block. It just adds a token that nobody ever borrowed.

Four rejected images later the pool holds six tokens for a limit of two, and the renderer is running three times its memory budget. Nothing errors; the ceiling has simply moved.

## Approach

1. Delete the explicit `pool <- slot` from the error path.
2. Keep the `return`: the deferred release runs on the way out, exactly once.
3. Leave the rejection counter and the ordered write alone.

## Solution

```go
// Package slotdoublerelease — Gopher Workplace challenge.
package slotdoublerelease

import "sync"

// ResizeImages resizes every image using a fixed pool of render slots and
// returns the resized keys in input order together with the number of images
// the renderer rejected.
//
// A slot is a token taken from the pool and given back when the work is done.
// The pool channel has headroom in its buffer for operational reasons, so
// returning a token twice does not block — it quietly enlarges the pool.
//
// Examples:
//
//	ResizeImages(["a" "b"], 2, resize)     => ["sm:a" "sm:b"], 0
//	ResizeImages(["bad-a"], 2, resize)     => [""], 1
//	ResizeImages(nil, 2, resize)           => [], 0
func ResizeImages(keys []string, limit int, resize func(slot int, key string) (string, error)) ([]string, int) {
	if len(keys) == 0 {
		return []string{}, 0
	}
	if limit < 1 {
		limit = 1
	}

	// Headroom in the buffer so operators can add slots at run time.
	pool := make(chan int, limit*4)
	for i := 0; i < limit; i++ {
		pool <- i
	}

	out := make([]string, len(keys))

	var mu sync.Mutex
	rejected := 0

	var wg sync.WaitGroup
	for i, key := range keys {
		wg.Add(1)
		go func(i int, key string) {
			defer wg.Done()

			slot := <-pool
			defer func() { pool <- slot }()

			small, err := resize(slot, key)
			if err != nil {
				mu.Lock()
				rejected++
				mu.Unlock()
				return
			}
			out[i] = small
		}(i, key)
	}
	wg.Wait()

	return out, rejected
}
```

## Walkthrough

- Every correctness case passes in both versions: the results and the rejection count never depended on how many tokens are in flight.
- `TestResizeImagesHoldsTheSlotLimit` rejects the first four images and then measures concurrency. In the broken version the pool has grown from two tokens to six, so six renders run at once; the injected resize sees `live > 2`, opens its gate, and the recorded peak fails the assertion.
- With the duplicate removed, the pool is invariant at two tokens, the gate is never opened, and each pair of renders waits out the 150 ms bound. The peak stays at 2.
- Note that the double release is invisible with a tight buffer: `make(chan int, limit)` would make the second send block and the bug would present as a hang instead. The headroom is what turns it into silent limit drift.

## Pitfalls

- Removing the `defer` and keeping explicit releases on both paths: correct until somebody adds a third exit, or `resize` panics.
- "Fixing" it by shrinking the buffer to `limit`: the second send now blocks forever — a different bug, not a fix.
- Returning the token before calling `resize`: no limit at all, and two goroutines share a slot.
- Assuming a channel send can detect a duplicate: it cannot; tokens are indistinguishable and the pool has no memory of who borrowed what.

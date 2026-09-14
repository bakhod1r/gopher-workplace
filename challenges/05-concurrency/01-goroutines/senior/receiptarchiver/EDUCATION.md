# Receipt Archiver

## Intuition

`wg.Done()` written at the bottom of a goroutine is a decrement that only the happy path pays. The moment an error branch returns early, the counter keeps a unit that nobody will ever give back, and `Wait` becomes a permanent block.

`defer` exists precisely so the bookkeeping does not depend on which way the code exits.

## Approach

1. Make `defer wg.Done()` the first line of the goroutine.
2. Delete the trailing `wg.Done()` so the counter is decremented exactly once.
3. Keep the error branch's early return — it is correct; it just must not own the bookkeeping.
4. `Wait` then returns once the last goroutine leaves, successfully or not.

## Solution

```go
// Package receiptarchiver — Gopher Workplace challenge.
package receiptarchiver

import "sync"

// ArchiveReceipts processes every item concurrently and returns how many succeeded
// plus the first error observed. It must return only after every goroutine has
// finished, whether that goroutine succeeded or failed.
//
// Examples:
//
//	ArchiveReceipts([]string{"a", "b"}, ok)   => 2, nil
//	ArchiveReceipts([]string{"a", "bad"}, f)  => 1, errFailed
//	ArchiveReceipts(nil, ok)                  => 0, nil
func ArchiveReceipts(receipts []string, archive func(string) error) (int, error) {
	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		done     int
		firstErr error
	)

	for _, item := range receipts {
		wg.Add(1)
		go func(item string) {
			defer wg.Done()
			err := archive(item)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				if firstErr == nil {
					firstErr = err
				}
				return
			}
			done++
		}(item)
	}

	wg.Wait()
	return done, firstErr
}
```

## Walkthrough

- `all_ok` passes even with the bug: every goroutine reaches the bottom and calls `Done`.
- `one_failure` puts one receipt down the error branch, so the counter never reaches zero and `Wait` blocks.
- The test runs the call in a goroutine with a two-second bounded wait and reports the hang as a failure instead of letting the timeout kill the binary.
- With `defer`, `all_failures` returns `0, errFailed` promptly — no goroutine reached the bottom, and it did not matter.

## Pitfalls

- Putting `defer wg.Done()` after a statement that can return or panic.
- Calling `Done` in both places — the counter goes negative and the WaitGroup panics.
- Holding the mutex across the call to the injected work function, turning the fan-out into a queue.
- Concluding the workers are slow when `Wait` never returns; the counter is simply short.

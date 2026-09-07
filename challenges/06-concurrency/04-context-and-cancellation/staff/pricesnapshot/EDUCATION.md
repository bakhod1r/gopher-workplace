# Price Snapshot

## Intuition

`snap` is written by one goroutine and read by another. That is legal only when a happens-before edge orders the two, and in this function exactly one edge exists: the pricing goroutine closes `done` *after* writing, and a receive from `done` observes that close.

The `ctx.Done()` case observes a completely different channel, closed by a completely different goroutine, for a completely different reason. Nothing about it says anything about `snap`. Reading `snap` there is a textbook data race: the race detector reports it, and on real hardware the caller can observe `Price` written and `Source` not — a quote that never existed.

The domain fix is also the simple one: on the cancellation path there *is* no snapshot. The caller gets an error, and errors do not come with data.

## Approach

1. On the `<-done` path, the write has been published: return `snap`.
2. On the `<-ctx.Done()` path, return the zero `Snapshot` and `ctx.Err()`.
3. Do not try to "salvage" a partial result — there is nothing valid to salvage.

## Solution

```go
func Quote(ctx context.Context, price func() Snapshot) (Snapshot, error) {
	var snap Snapshot
	done := make(chan struct{})

	go func() {
		snap = price()
		close(done)
	}()

	select {
	case <-done:
		return snap, nil
	case <-ctx.Done():
		return Snapshot{}, ctx.Err()
	}
}
```

## Walkthrough

- Both happy-path cases pass with the bug: the engine wins, `<-done` is taken, and the read is properly ordered.
- `TestCancelledQuoteDoesNotReadTheSnapshot` forces the losing interleaving deterministically — the context is cancelled before `Quote` is called, and `price` parks on a release gate so its write is guaranteed to happen after `Quote` returned.
- With the bug, `-race` reports the write in the pricing goroutine racing with the read in `Quote`, and the value assertion independently catches the non-zero snapshot returned alongside an error.
- The test then releases the gate and waits for the pricing goroutine to finish, so nothing is left running when the round ends, and settles the goroutine count at the end.

## Pitfalls

- Returning a partially written result "because it might be useful": it is unordered memory, not data.
- Guarding `snap` with a mutex and keeping the read: correct memory-wise, and still returns a snapshot that may not have been computed.
- Copying `snap` into a local before the `select` — the copy is taken before the write and is just as unordered.
- Assuming the race is theoretical because the read happens *earlier* in wall-clock time; the memory model does not care about wall clocks.

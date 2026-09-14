# Hedged Shard Search

## Intuition

Hedging is cheap only if the losers are stopped. The goroutines here are already written to be cancellable — they wait on `hits <- hit` *or* `<-done`. The missing piece is the one line that fires the cancellation, and its absence produces no error at all, just a slow leak.

## Approach

1. Note that `done` is created and passed to every query, but never closed.
2. Once the collection loop has the hits it needs, no further hit will be received.
3. Close `done` right there, before returning.

## Solution

```go
	var found []string
	for i := 0; i < want && i < len(shards); i++ {
		found = append(found, <-hits)
	}

	// CHANGE CODE BELOW THIS LINE
	close(done)
	// CHANGE CODE ABOVE THIS LINE

	return found
```

## Walkthrough

Three shards, `want` 1. Shard A answers, the loop takes its hit and finishes. Shards B and C are still inside `query`, waiting on `done`, and `hits` is unbuffered with nobody left to receive — so without `close(done)` they wait for ever, holding a goroutine and a shard connection each. Closing `done` makes both `<-done` arms ready at once: the queries return, the goroutines take their `case <-done` escape from the send, and everything retires.

## Pitfalls

- `defer close(done)` before the goroutines are started is fine; closing it *inside* a goroutine is not — several would close the same channel.
- Sending a value per loser instead of closing: you must then know exactly how many losers there are, and a miscount leaks again.
- Buffering `hits` to `len(shards)` so the sends never block: the goroutines finish, but the queries themselves are never cancelled and keep their connections.
- Returning before the close so the deferred cleanup "happens later" — there is no later; the function's frame is gone and the goroutines are still parked.

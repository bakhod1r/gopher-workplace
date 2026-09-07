# Order Event Deduplication

## Intuition

A filter stage is the simplest pipeline shape: read one, decide, maybe write one. The interesting part is *where the memory lives*. Put `seen` inside the goroutine and the whole concurrency question disappears — one goroutine owns it, so no one can race with it.

## Approach

1. Make `out` and start a goroutine with `defer close(out)`.
2. Declare `seen := make(map[string]bool)` inside that goroutine.
3. `range` the input; `continue` on a known ID.
4. Otherwise record it and forward it.

## Solution

```go
func DedupeOrderEvents(in <-chan string) <-chan string {
	out := make(chan string)

	go func() {
		defer close(out)

		seen := make(map[string]bool)
		for id := range in {
			if seen[id] {
				continue
			}
			seen[id] = true
			out <- id
		}
	}()

	return out
}
```

## Walkthrough

`o1,o1,o2` on an unbuffered channel. `o1` is unseen, so it is recorded and sent — the send parks until the consumer takes it. The second `o1` hits the map and is dropped without ever touching `out`, so the consumer never blocks on a value that will not come. `o2` goes through, the input closes, `range` ends, and the deferred close ends the consumer's loop.

## Pitfalls

- Declaring `seen` outside the goroutine and sharing it across calls: now two pipelines race on one map, and Go will fatal on concurrent map writes.
- Comparing against only the previous ID — that collapses adjacent repeats and misses the replay that arrives ten events later.
- Buffering the entire input into a slice before emitting: correct output, but the stage stops being a stream.
- Treating `""` as "no ID" and skipping it; the contract says an empty ID is an ID.

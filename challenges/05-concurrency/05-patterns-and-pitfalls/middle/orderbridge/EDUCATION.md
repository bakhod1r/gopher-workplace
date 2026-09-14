# Warehouse Order Bridge

## Intuition

Fan-in merges streams in *any* order. A bridge merges them in *sequence*: stream one is drained completely, then stream two. That is what makes it the right tool when the batches carry an ordering the consumer must preserve — a manifest for warehouse A must print before warehouse B's.

## Approach

1. Producer goroutine: for each batch make a channel buffered to `len(batch)`, fill it, close it, then send that channel on `chanStream` (selecting on `done`). `defer close(chanStream)`.
2. Bridge goroutine: outer `select` receives the next stream, returning if `chanStream` is closed or `done` fires; inner `for o := range stream` republishes on `bridged`, again selecting on `done`. `defer close(bridged)`.
3. Collector: `for o := range bridged { out = append(out, label(o)) }` on the calling goroutine.

## Solution

```go
func ShipManifests(done <-chan struct{}, batches [][]string, label func(string) string) []string {
	chanStream := make(chan (<-chan string))
	go func() {
		defer close(chanStream)
		for _, batch := range batches {
			stream := make(chan string, len(batch))
			for _, order := range batch {
				stream <- order
			}
			close(stream)

			select {
			case <-done:
				return
			case chanStream <- stream:
			}
		}
	}()

	bridged := make(chan string)
	go func() {
		defer close(bridged)
		for {
			var stream <-chan string
			select {
			case <-done:
				return
			case s, ok := <-chanStream:
				if !ok {
					return
				}
				stream = s
			}
			for order := range stream {
				select {
				case <-done:
					return
				case bridged <- order:
				}
			}
		}
	}()

	out := []string{}
	for order := range bridged {
		out = append(out, label(order))
	}
	return out
}
```

## Walkthrough

`[["o1" "o2"] ["o3"]]` becomes two closed, buffered channels. The bridge receives the first, ranges it — republishing `o1` then `o2` — and only when that `range` ends does it go back for the second. The collector sees one flat, ordered stream and never learns that two channels existed.

An empty batch produces a closed, empty channel: the inner `range` ends immediately and the bridge moves on, which is why `[nil ["o1"] []]` yields exactly one label.

When `done` is already closed, the producer's first `select` returns and closes `chanStream`; the bridge's outer `select` sees either `done` or the closed stream, closes `bridged`, and the collector's `range` ends with an empty slice.

## Pitfalls

- Declaring `chanStream` as `chan chan string` and then trying to send a `<-chan string` — the element type must be the receive-only `(<-chan string)` the bridge hands out.
- Filling the batch channel unbuffered before anyone reads: the producer deadlocks on its own send.
- Forgetting `close(stream)`: the bridge's inner `range` never ends and the second batch is never reached.
- Handling `ok` from `<-chanStream` incorrectly: a closed channel yields the zero value forever, so without the `if !ok { return }` the bridge spins on a nil stream.

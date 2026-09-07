# Warehouse Manifest Bridge

## Intuition

A receive from a closed channel does not fail — it returns the element type's zero value, immediately, forever. Here the element type is `<-chan string`, so once the producer closes `chanStream` the bridge's next receive hands it a `nil` channel. `for order := range nil` blocks forever, the deferred `close(bridged)` never runs, and the caller's `range bridged` waits for a close that will never come.

Every order was already republished correctly. The pipeline simply cannot tell that it is finished.

## Approach

1. Use the two-value receive: `stream, ok := <-chanStream`.
2. When `ok` is false the sequence of batches is over — `return`, which fires the deferred `close(bridged)` and ends the caller's loop.
3. Everything else is unchanged: the inner `range` still drains one batch fully before the next is taken, which is what keeps batch order.

## Solution

```go
// Package bridgeignoresok — Gopher Workplace challenge.
package bridgeignoresok

// ShipManifests flattens a sequence of per-warehouse manifest batches into one
// shipping stream. Each batch becomes its own channel, a channel of channels
// carries them in order, and the bridge drains one before taking the next.
//
// Examples:
//
//	ShipManifests([["o1" "o2"] ["o3"]], label) => ["lbl:o1" "lbl:o2" "lbl:o3"]
//	ShipManifests([nil ["o1"]], label)         => ["lbl:o1"]
//	ShipManifests(nil, label)                  => []
func ShipManifests(batches [][]string, label func(string) string) []string {
	out := []string{}
	if len(batches) == 0 {
		return out
	}

	chanStream := make(chan (<-chan string))
	go func() {
		defer close(chanStream)
		for _, batch := range batches {
			stream := make(chan string, len(batch))
			for _, order := range batch {
				stream <- order
			}
			close(stream)
			chanStream <- stream
		}
	}()

	bridged := make(chan string)
	go func() {
		defer close(bridged)
		for {
			stream, ok := <-chanStream
			if !ok {
				return
			}

			for order := range stream {
				bridged <- order
			}
		}
	}()

	for order := range bridged {
		out = append(out, label(order))
	}
	return out
}
```

## Walkthrough

- Every case hangs in the broken version, including `no_batches`— well, almost: that one is caught by the guard at the top, which is the only reason one test would pass. The bounded `ship` helper turns the rest into named failures.
- Trace `[["o1" "o2"] ["o3"]]`: the bridge takes batch one, republishes `o1` and `o2`, takes batch two, republishes `o3`, then receives from a closed `chanStream`. With the fix it returns; without it, it parks on a nil channel holding the entire pipeline open.
- `empty_batch_skipped` shows why the inner loop is a `range`: an empty batch is a closed, empty channel, so the loop ends immediately and the bridge moves on.
- The 600-order case confirms the fix is about termination, not throughput — batch order is preserved because the bridge is sequential by construction.

## Pitfalls

- Checking `if stream == nil` instead of using `ok`: it works here by accident, and breaks the moment a producer legitimately sends a nil channel.
- Closing `bridged` from the consumer to break the hang: the bridge then panics on its next send.
- Ranging `chanStream` directly (`for stream := range chanStream`): actually the cleanest fix of all — it handles the close for you.
- Adding a timeout to the bridge: it turns a logic error into a latency budget.

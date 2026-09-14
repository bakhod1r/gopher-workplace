# Audit Batch Flush

## Intuition

A batching stage is a loop plus one statement after it. The loop handles "the buffer is full"; the statement after handles "the stream ended and the buffer is not empty". Drop the second and the code still looks complete — because the only inputs that expose the gap are the ones whose length is not a multiple of the batch size.

The pre-computed `nBatches` is the tell: the function already allocated a slot for the tail batch, and nothing ever fills it, so the last receipt is the empty string.

## Approach

1. After the range loop, check whether `buf` still holds events.
2. If it does, send it as one final batch with the next sequence number.
3. Leave the fresh-buffer allocation in place: emitting `buf` and then continuing to `append` to the same slice would let the batcher overwrite events a shipper is still reading.

## Solution

```go
// Package auditbatchflush — Gopher Workplace challenge.
package auditbatchflush

import "sync"

// ShipAuditEvents groups audit events into batches of at most size and ships
// them with a pool of workers, returning one receipt per batch in batch order.
//
// The compliance sink bills per request, so events are batched — and an audit
// log that quietly loses its tail is worse than no audit log at all.
//
// Examples:
//
//	ShipAuditEvents(["a" "b" "c"], 2, 2, ship) => ["0:a+b" "1:c"]
//	ShipAuditEvents(["a"], 5, 2, ship)         => ["0:a"]
//	ShipAuditEvents(nil, 2, 2, ship)           => []
func ShipAuditEvents(events []string, size, workers int, ship func(seq int, batch []string) string) []string {
	if len(events) == 0 {
		return []string{}
	}
	if size < 1 {
		size = 1
	}
	if workers < 1 {
		workers = 1
	}

	nBatches := (len(events) + size - 1) / size
	out := make([]string, nBatches)

	type batch struct {
		seq    int
		events []string
	}
	batches := make(chan batch)

	go func() {
		defer close(batches)

		seq := 0
		buf := make([]string, 0, size)
		for _, e := range events {
			buf = append(buf, e)
			if len(buf) < size {
				continue
			}
			batches <- batch{seq: seq, events: buf}
			seq++
			buf = make([]string, 0, size)
		}
		if len(buf) > 0 {
			batches <- batch{seq: seq, events: buf}
		}
	}()

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for b := range batches {
				out[b.seq] = ship(b.seq, b.events)
			}
		}()
	}
	wg.Wait()

	return out
}
```

## Walkthrough

- `exact_multiple` passes in both versions — four events, size two, two full batches, nothing left over. This is the case most people write first, and it is exactly the case that hides the bug.
- `short_final_batch` and `size_above_count` fail immediately without the flush: the receipt slice has the right length but its last entry is `""`, because `nBatches` counted a batch that was never shipped.
- `TestShipAuditEventsKeepsEveryEvent` quantifies the damage: 1 001 events at size 8 lose exactly one record, and the assertion names the cause.
- `one_per_batch` is a useful sanity check in the other direction: with `size` 1 the buffer is flushed on every iteration and is always empty at the end, so the added statement does nothing.

## Pitfalls

- `buf = buf[:0]` instead of a fresh `make`: every batch then aliases the same array, and a shipper can read events that have already been overwritten.
- Flushing unconditionally: an input that *is* an exact multiple then ships an empty final batch and bills the sink for nothing.
- Fixing it by allocating `out` from the number of batches actually sent: that hides the symptom and keeps losing events.
- Moving the flush before `close(batches)` but after the `defer`: `defer` runs last anyway, so ordinary statement order is what matters here.

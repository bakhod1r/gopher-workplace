# Drop Oldest

## Intuition

Both drop policies are bounded and neither blocks, so a load test cannot tell them apart — only the *content* of the buffer can. The planted `default: return` implements drop-newest: once the exporter falls behind, the sink freezes with the samples from the moment it filled up, and every sample after that is thrown away. The dashboard then shows a snapshot of the past that never updates, which is worse than showing nothing.

Drop-oldest is the same `select`/`default` idiom applied twice: a non-blocking send to enqueue, and a non-blocking receive to evict. The eviction has to be non-blocking too — the exporter may have drained the buffer between the two statements, and a blind `<-s.ch` would then park the collector, which is precisely what the design forbids.

For the same reason the enqueue is a loop: after evicting, another goroutine may have refilled the slot.

## Approach

1. Try a non-blocking send; if it succeeds, done.
2. Otherwise evict with a non-blocking receive.
3. Loop back and try the send again.

## Solution

```go
for {
	select {
	case s.ch <- v:
		return
	default:
	}
	// The exporter is behind and the buffer is full: discard the oldest
	// sample to make room, then try again.
	select {
	case <-s.ch:
	default:
	}
}
```

## Walkthrough

- `under_capacity` and `exactly_full` pass with the bug: nothing is ever dropped, so the policy is not exercised.
- `one_over` is the smallest discriminator — one sample too many, and the buggy sink keeps `0,1,2` instead of `1,2,3`.
- `capacity_one` is the degenerate case that catches an eviction that frees the wrong number of slots.
- The 500_000-sample flood proves three things at once: `Offer` never blocked (bounded by a timeout), the bound held exactly, and the surviving samples are the *last* 128 — checked by value, not by count.
- Reading a channel is FIFO, so "the oldest" is simply the next receive; no ring-buffer index arithmetic is needed.

## Pitfalls

- Dropping the incoming sample — the defect here; bounded, cheap, and it inverts the product requirement.
- Evicting with a blocking `<-s.ch`: a concurrent drain can empty the buffer first, and the collector parks.
- Evicting once and sending unconditionally: the send can still find the buffer full again and block.
- Reaching for a mutex-guarded slice ring: correct, and it gives up the channel's built-in blocking receive for the exporter.

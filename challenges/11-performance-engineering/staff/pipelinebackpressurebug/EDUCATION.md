# The Pipeline Stage With No Backpressure

## Intuition

A buffered channel applies backpressure by blocking the sender once the buffer is full. Size the buffer at the whole stream and that never happens: the producer runs to completion at memory speed, the entire input sits in the channel, and the consumer starts on a queue that is already as large as the batch. The stage becomes a copy of the input with extra steps.

The limit `l` is already computed one line above. Sizing the channel by `min(n, l)` bounds the footprint by configuration while still not over-reserving for a stream shorter than the limit.

## Approach

1. Notice that `l` is computed and then only stored, never used for the buffer.
2. Size the channel by the smaller of the stream length and the limit.

## Solution

```go
return &Stage{ch: make(chan int, min(n, l)), limit: l}
```

## Walkthrough

`TestBufferIsIndependentOfStreamSize` builds two stages with the same limit of 8, one for 1000 items and one for 100000. With the bug their capacities are 1000 and 100000 — the buffer is a function of the input, which is exactly the property the limit was meant to remove. With the fix both are 8. `TestRunAtScaleStaysBounded` then streams 100000 items through a limit-8 stage: the results still come back in order (`out[50000]` is 50001), and `Peak`, the largest queue depth the producer ever observed, is at most 8 instead of climbing towards 100000. `TestShortStreamNeedsNoMoreThanItsLength` keeps `min` honest: a two-item stream gets two slots, not four.

## Pitfalls

- `make(chan int, l)` without the `min`: bounded, but a two-item stream now reserves the full limit, which the short-stream test catches.
- An unbuffered channel: it does bound memory, but it also forces a full rendezvous on every item and loses the small amount of pipelining the limit is there to allow.
- Draining into a slice inside the producer to "smooth things out": the slice is then the unbounded queue, and the channel's capacity stops meaning anything.
